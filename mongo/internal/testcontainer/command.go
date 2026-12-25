package testcontainer

import (
	"context"
	"errors"
	"fmt"
	"net"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/x/mongo/driver/wiremessage"

	"github.com/bytebase/omni/enginetest/tape"
)

// Connect returns a mongo-go-driver client whose server is t's tape in pin row
// role: the client is the real one, and its connection answers each command
// from the tape, or, in a recording, from the pinned server. It is for
// mongo/internal/shell, whose work is the commands it makes the client send;
// Open's tape sits above the shell and would replay past it.
//
// Every test of a role shares one server, so a test names its own database.
func Connect(t testing.TB, role string) *mongo.Client {
	t.Helper()
	s := &commandServer{objectIDs: newObjectIDs()}
	var session context.Context
	s.tape = tape.OpenRaw(t, commands, role, func(request string) (string, error) {
		if session == nil {
			client := live(t, role)
			emptyOnce(t, client, role)
			// One session for the whole stream: a server lets only the
			// session that opened a cursor read on from it.
			opened, err := client.StartSession()
			if err != nil {
				return "", err
			}
			t.Cleanup(func() { opened.EndSession(context.Background()) })
			session = mongo.NewSessionContext(context.Background(), opened)
		}
		answer, err := liveCommand(session, live(t, role), request)
		if err != nil {
			t.Errorf("testcontainer: %s: %v", request, err)
		}
		return answer, err
	})
	var err error
	if s.hello, err = s.answer("admin", bson.D{{Key: "hello", Value: int32(1)}}); err != nil {
		t.Fatalf("testcontainer: connect: %v", err)
	}

	client, err := mongo.Connect(options.Client().
		ApplyURI("mongodb://tape/?directConnection=true").
		SetDialer(s).
		SetRegistry(sortedRegistry()))
	if err != nil {
		t.Fatalf("testcontainer: connect: %v", err)
	}
	t.Cleanup(func() { _ = client.Disconnect(context.Background()) })
	return client
}

// sortedRegistry encodes a map with its keys sorted, where the client encodes
// Go's random order, so that a test writing its documents as bson.M sends the
// same command in every run.
func sortedRegistry() *bson.Registry {
	registry := bson.NewRegistry()
	encode := bson.ValueEncoderFunc(func(ec bson.EncodeContext, w bson.ValueWriter, v reflect.Value) error {
		doc := reflect.ValueOf(ordered(v.Interface()))
		encoder, err := ec.LookupEncoder(doc.Type())
		if err != nil {
			return err
		}
		return encoder.EncodeValue(ec, w, doc)
	})
	registry.RegisterTypeEncoder(reflect.TypeFor[bson.M](), encode)
	registry.RegisterTypeEncoder(reflect.TypeFor[map[string]any](), encode)
	return registry
}

// commands is how Connect reaches the pinned servers.
var commands = &tape.Server{Pins: Pins, Codec: commandCodec{}}

// commandCodec renames the ObjectIDs a server makes up, for an upsert that
// inserts. An ObjectID starts with the time it was made, so these start with
// the recording's, and every ObjectID a test writes out is older.
type commandCodec struct{}

func (commandCodec) EncodeError(error) (string, bool) { return "", false }

func (commandCodec) DecodeError(text string) error { return errors.New(text) }

var recentObjectID = regexp.MustCompile(`"\$oid":"[67][0-9a-f]{23}"`)

func (commandCodec) MadeUp() *regexp.Regexp { return recentObjectID }

func (commandCodec) StandIn(_ string, n int) string {
	return fmt.Sprintf(`"$oid":"7fffffff%016x"`, n)
}

// commandServer is the MongoDB server a Connect client dials: it reads the
// client's commands off the wire and answers them from a tape.
type commandServer struct {
	tape      *tape.Raw
	hello     bson.Raw
	mu        sync.Mutex
	objectIDs *objectIDs
}

// commandRequest is one command as a tape holds it.
type commandRequest struct {
	Database string `bson:"database"`
	Command  bson.D `bson:"command"`
}

// DialContext opens a connection to the tape.
func (s *commandServer) DialContext(context.Context, string, string) (net.Conn, error) {
	c := &commandConn{server: s}
	c.ready.L = &c.mu
	return c, nil
}

// answer returns the tape's answer to one command.
func (s *commandServer) answer(database string, command bson.D) (bson.Raw, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	request, err := bson.MarshalExtJSON(commandRequest{database, wholeLimit(command)}, true, false)
	if err != nil {
		return nil, err
	}
	text, err := s.tape.Do(s.objectIDs.hide(string(request)))
	if err != nil {
		return nil, err
	}
	var reply bson.D
	if err := bson.UnmarshalExtJSON([]byte(s.objectIDs.show(text)), true, &reply); err != nil {
		return nil, fmt.Errorf("unreadable answer: %w", err)
	}
	return bson.Marshal(reply)
}

// limitStep is the least maxTimeMS a tape holds; see wholeLimit.
const limitStep = 5000

// wholeLimit rounds a command's maxTimeMS up to a multiple of limitStep. The
// client sends what is left of its context's deadline, so a 5000ms limit goes
// out as 4999 when the machine is busy, and the tape would not know the
// command.
func wholeLimit(command bson.D) bson.D {
	command = slices.Clone(command)
	for i, field := range command {
		if left, ok := field.Value.(int64); ok && field.Key == "maxTimeMS" {
			command[i].Value = (left + limitStep - 1) / limitStep * limitStep
		}
	}
	return command
}

// respond answers one wire message, with nil when the client asked for no
// reply.
func (s *commandServer) respond(message []byte) ([]byte, error) {
	_, requestID, _, opcode, body, ok := wiremessage.ReadHeader(message)
	if !ok {
		return nil, errors.New("unreadable message header")
	}
	var reply bson.Raw
	switch opcode {
	case wiremessage.OpQuery:
		// The client's first message on a connection, always a hello.
		reply = s.hello
	case wiremessage.OpMsg:
		flags, command, err := readCommand(body)
		if err != nil {
			return nil, err
		}
		if name := command[0].Key; name == "hello" || name == "isMaster" {
			reply = s.hello
			break
		}
		var database string
		sent := command[:0]
		for _, field := range command {
			switch field.Key {
			case "$db":
				database, _ = field.Value.(string)
			case "$readPreference": // the live client adds its own
			default:
				sent = append(sent, field)
			}
		}
		if reply, err = s.answer(database, sent); err != nil {
			return nil, err
		}
		if flags&wiremessage.MoreToCome != 0 {
			return nil, nil
		}
	default:
		return nil, fmt.Errorf("unexpected wire message %v", opcode)
	}
	index, out := wiremessage.AppendHeaderStart(nil, wiremessage.NextRequestID(), requestID, wiremessage.OpMsg)
	out = wiremessage.AppendMsgFlags(out, 0)
	out = wiremessage.AppendMsgSectionType(out, wiremessage.SingleDocument)
	out = append(out, reply...)
	length := len(out) - int(index)
	out[index], out[index+1], out[index+2], out[index+3] = byte(length), byte(length>>8), byte(length>>16), byte(length>>24)
	return out, nil
}

// readCommand reads an OP_MSG body as one command document, with a document
// sequence, such as an insert's documents, as the array field it stands for.
func readCommand(body []byte) (wiremessage.MsgFlag, bson.D, error) {
	unreadable := errors.New("unreadable OP_MSG")
	flags, body, ok := wiremessage.ReadMsgFlags(body)
	if !ok {
		return 0, nil, unreadable
	}
	var command, sequences bson.D
	for len(body) > 0 {
		var kind wiremessage.SectionType
		if kind, body, ok = wiremessage.ReadMsgSectionType(body); !ok {
			return 0, nil, unreadable
		}
		if kind == wiremessage.SingleDocument {
			doc, rest, ok := wiremessage.ReadMsgSectionSingleDocument(body)
			if !ok {
				return 0, nil, unreadable
			}
			if err := bson.Unmarshal(doc, &command); err != nil {
				return 0, nil, err
			}
			body = rest
			continue
		}
		name, docs, rest, ok := wiremessage.ReadMsgSectionDocumentSequence(body)
		if !ok {
			return 0, nil, unreadable
		}
		values := make(bson.A, len(docs))
		for i, doc := range docs {
			values[i] = bson.Raw(doc)
		}
		sequences = append(sequences, bson.E{Key: name, Value: values})
		body = rest
	}
	if len(command) == 0 {
		return 0, nil, unreadable
	}
	return flags, append(command, sequences...), nil
}

// commandConn is one connection to a commandServer. A write holds one whole
// message and is answered before it returns.
type commandConn struct {
	server *commandServer
	mu     sync.Mutex
	ready  sync.Cond
	unread []byte
	closed bool
}

func (c *commandConn) Write(message []byte) (int, error) {
	reply, err := c.server.respond(message)
	if err != nil {
		return 0, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.unread = append(c.unread, reply...)
	c.ready.Broadcast()
	return len(message), nil
}

func (c *commandConn) Read(b []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for len(c.unread) == 0 && !c.closed {
		c.ready.Wait()
	}
	if c.closed {
		return 0, net.ErrClosed
	}
	n := copy(b, c.unread)
	c.unread = c.unread[n:]
	return n, nil
}

func (c *commandConn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closed = true
	c.ready.Broadcast()
	return nil
}

func (*commandConn) LocalAddr() net.Addr              { return &net.TCPAddr{} }
func (*commandConn) RemoteAddr() net.Addr             { return &net.TCPAddr{} }
func (*commandConn) SetDeadline(time.Time) error      { return nil }
func (*commandConn) SetReadDeadline(time.Time) error  { return nil }
func (*commandConn) SetWriteDeadline(time.Time) error { return nil }

// objectIDs holds the ObjectIDs this process's client made up, for an insert
// whose document has no _id, as stand-ins numbered in the order the test sent
// them. A replay makes up others, so the codec, which renames only in a
// recording, cannot do this.
type objectIDs struct {
	madeUp  *regexp.Regexp
	standIn map[string]string
	real    map[string]string
}

var standInObjectID = regexp.MustCompile(`"\$oid":"0{12}[0-9a-f]{12}"`)

func newObjectIDs() *objectIDs {
	// An ObjectID is a time, five bytes the process picks once, and a counter.
	process := bson.NewObjectID().Hex()[8:18]
	return &objectIDs{
		madeUp:  regexp.MustCompile(`"\$oid":"[0-9a-f]{8}` + process + `[0-9a-f]{6}"`),
		standIn: map[string]string{},
		real:    map[string]string{},
	}
}

func (o *objectIDs) hide(text string) string {
	return o.madeUp.ReplaceAllStringFunc(text, func(id string) string {
		if _, ok := o.standIn[id]; !ok {
			in := fmt.Sprintf(`"$oid":"%024x"`, len(o.standIn)+1)
			o.standIn[id], o.real[in] = in, id
		}
		return o.standIn[id]
	})
}

func (o *objectIDs) show(text string) string {
	return standInObjectID.ReplaceAllStringFunc(text, func(in string) string {
		if id, ok := o.real[in]; ok {
			return id
		}
		return in
	})
}

// --- the live server's answers ---

// liveCommand runs one command on the pinned server and returns the answer a
// tape holds, which for a refused command is the refusal.
func liveCommand(ctx context.Context, client *mongo.Client, text string) (string, error) {
	var request commandRequest
	if err := bson.UnmarshalExtJSON([]byte(text), true, &request); err != nil {
		return "", fmt.Errorf("unreadable request: %w", err)
	}
	raw, err := client.Database(request.Database).RunCommand(ctx, request.Command).Raw()
	var commandError mongo.CommandError
	var writeError mongo.WriteException
	switch {
	case err == nil:
	case errors.As(err, &commandError) && commandError.Raw != nil:
		raw = commandError.Raw
	case errors.As(err, &writeError) && writeError.Raw != nil:
		raw = writeError.Raw
	default:
		return "", err
	}
	var reply bson.D
	if err := bson.Unmarshal(raw, &reply); err != nil {
		return "", err
	}
	answer, err := bson.MarshalExtJSON(steady(request.Command, reply), true, false)
	return string(answer), err
}

// steady narrows an answer to what does not change between runs of one
// command: it drops clocks, counters, sizes on disk, and what names the host.
func steady(command, reply bson.D) bson.D {
	reply = without(reply, "$clusterTime", "operationTime")
	switch command[0].Key {
	case "hello":
		return only(reply, "isWritablePrimary", "maxBsonObjectSize", "maxMessageSizeBytes", "maxWriteBatchSize", "minWireVersion", "maxWireVersion", "readOnly", "ok")
	case "serverStatus":
		return only(reply, "version", "process", "ok")
	case "hostInfo":
		return only(reply, "ok")
	case "listCommands":
		for i, field := range reply {
			if commands, ok := field.Value.(bson.D); ok && field.Key == "commands" {
				reply[i].Value = only(commands, "find", "ping")
			}
		}
	case "dbStats":
		return only(reply, "db", "collections", "views", "objects", "indexes", "ok")
	case "collStats":
		reply = only(reply, "ns", "count", "size", "capped", "nindexes", "storageSize", "totalIndexSize", "ok")
		for i, field := range reply {
			if field.Key == "storageSize" || field.Key == "totalIndexSize" {
				reply[i].Value = int32(4096) // a page, which is when the server last wrote it
			}
		}
	case "validate":
		return only(reply, "ns", "nrecords", "nIndexes", "valid", "ok")
	case "explain":
		return deepWithout(reply, "serverInfo", "executionTimeMillis", "executionTimeMillisEstimate", "optimizationTimeMillis")
	case "aggregate":
		if readsCollStats(command) {
			return deepWithout(reply, "host", "localTime", "latency", "histogram")
		}
	case "listCollections":
		reply = deepWithout(reply, "uuid")
		sortBatch(reply)
	}
	return reply
}

// sortBatch orders a listCollections answer by name: MongoDB lists
// collections in a hash order that changes between runs.
func sortBatch(reply bson.D) {
	for _, field := range reply {
		cursor, ok := field.Value.(bson.D)
		if !ok || field.Key != "cursor" {
			continue
		}
		for _, field := range cursor {
			if batch, ok := field.Value.(bson.A); ok && field.Key == "firstBatch" {
				sort.SliceStable(batch, func(i, j int) bool { return docName(batch[i]) < docName(batch[j]) })
			}
		}
	}
}

func docName(v any) string {
	doc, _ := v.(bson.D)
	for _, field := range doc {
		if field.Key == "name" {
			name, _ := field.Value.(string)
			return name
		}
	}
	return ""
}

// readsCollStats reports whether an aggregate reads a collection's statistics
// rather than its documents.
func readsCollStats(command bson.D) bool {
	for _, field := range command {
		if pipeline, ok := field.Value.(bson.A); ok && field.Key == "pipeline" && len(pipeline) > 0 {
			stage, ok := pipeline[0].(bson.D)
			return ok && len(stage) > 0 && stage[0].Key == "$collStats"
		}
	}
	return false
}

// deepWithout returns doc with the named fields dropped at every depth.
func deepWithout(doc bson.D, keys ...string) bson.D {
	var drop func(v any) any
	drop = func(v any) any {
		switch v := v.(type) {
		case bson.D:
			v = without(v, keys...)
			for i := range v {
				v[i].Value = drop(v[i].Value)
			}
			return v
		case bson.A:
			for i := range v {
				v[i] = drop(v[i])
			}
		}
		return v
	}
	return drop(doc).(bson.D)
}

func only(doc bson.D, keys ...string) bson.D {
	return filter(doc, keys, true)
}

func without(doc bson.D, keys ...string) bson.D {
	return filter(doc, keys, false)
}

func filter(doc bson.D, keys []string, keep bool) bson.D {
	named := map[string]bool{}
	for _, key := range keys {
		named[key] = true
	}
	out := bson.D{}
	for _, field := range doc {
		if named[field.Key] == keep {
			out = append(out, field)
		}
	}
	return out
}
