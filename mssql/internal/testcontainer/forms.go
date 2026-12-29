package testcontainer

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"

	"github.com/bytebase/omni/enginetest"
)

// Forms is a ScriptDOM process of its own that names the grammar forms of
// statements, for the DDL corpus (mssql/scriptdom's MSSQL_HARNESS_FORMS mode).
type Forms struct {
	mu   sync.Mutex
	name string
	cmd  *exec.Cmd
	in   io.WriteCloser
	out  *bufio.Reader
}

// formsMemory is the limit of the container it runs in.
const formsMemory = "1g"

// StartForms builds and starts the harness at the pinned ScriptDOM.
func StartForms(ctx context.Context) (*Forms, error) {
	pin, err := enginetest.LoadPin(Pins, ScriptDOM)
	if err != nil {
		return nil, err
	}
	if err := harnessVersions(pin); err != nil {
		return nil, err
	}
	name := fmt.Sprintf("omni-scriptdom-forms-%d", os.Getpid())
	cmd, err := harnessCommand(pin, name, "MSSQL_HARNESS_FORMS=1", "--memory", formsMemory, "--memory-swap", formsMemory)
	if err != nil {
		return nil, err
	}
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &Forms{name: name, cmd: cmd, in: in, out: bufio.NewReader(out)}, nil
}

// Close ends the process and removes its container.
func (f *Forms) Close() {
	f.in.Close()
	_ = f.cmd.Wait()
	_ = exec.Command("docker", "rm", "-f", f.name).Run()
}

// Ask sends one request (Program.cs, RunForms) and returns the forms it
// answers with, or the errors of a statement the parser refuses.
func (f *Forms) Ask(request string) (forms, refused []string, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, err := fmt.Fprintln(f.in, request); err != nil {
		return nil, nil, fmt.Errorf("write to the ScriptDOM harness: %w", err)
	}
	line, err := f.out.ReadString('\n')
	if err != nil {
		return nil, nil, fmt.Errorf("read from the ScriptDOM harness: %w", err)
	}
	var a struct {
		Error  string   `json:"error"`
		Errors []string `json:"errors"`
		Forms  []string `json:"forms"`
	}
	if err := json.Unmarshal([]byte(line), &a); err != nil {
		return nil, nil, fmt.Errorf("the ScriptDOM harness answered %q: %w", line, err)
	}
	if a.Error != "" {
		return nil, nil, fmt.Errorf("the ScriptDOM harness: %s", a.Error)
	}
	return a.Forms, a.Errors, nil
}

// Forms are the forms of a statement as TSql<parser>Parser reads it.
func (f *Forms) Forms(parser int, quotedIdentifiers bool, sql string) (forms, refused []string, err error) {
	quoted := "off"
	if quotedIdentifiers {
		quoted = "on"
	}
	return f.Ask(fmt.Sprintf("forms %d %s %s", parser, quoted, base64.StdEncoding.EncodeToString([]byte(sql))))
}
