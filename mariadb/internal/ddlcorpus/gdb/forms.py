# Writes each reduction the server's two parsers make to /trace/forms.txt:
#
#   PARSE MYSQLparse        a parse starts; ORAparse under sql_mode=ORACLE
#   <n>                     it reduces by rule n - 1 of its grammar
#
# bison's parser is one function, which looks up the length of the rule it is
# about to reduce in one place, "yylen = yyr2[yyn]". No symbol names the place:
# it is a load of a signed byte from a table (the lengths) by an index (the
# rule), in whose neighborhood "1 - yylen" is computed for the default action.
# /trace/lengths-<parser>.txt holds the table, which the recorder holds the
# release's grammar to.
import os
import re

exec(open("/omni/attached.py").read())

out = open("/trace/forms.txt", "w", buffering=1)
LOAD = re.compile(r"movsbl\s+(?:0x0)?\((%\w+),(%\w+),1\),(%\w+)")


def reduction(name, start, size):
    """The address of the load, and the registers of its table and index."""
    code = gdb.selected_frame().architecture().disassemble(start, start + size - 1)
    found = []
    for i, ins in enumerate(code):
        m = LOAD.search(ins["asm"])
        if not m:
            continue
        near = [x["asm"] for x in code[i + 1 : i + 25]]
        one = any("mov" in a and "$0x1," in a for a in near[:6])
        minus = any("sub" in a for a in near[:8])
        switch = any(re.search(r"jmp\s+\*|cmp", a) for a in near)
        if one and minus and switch:
            found.append((ins["addr"], m.group(1), m.group(2)))
    if len(found) != 1:
        raise gdb.GdbError("%s: %d places look up a rule's length: %s" % (name, len(found), found))
    return found[0]


class Parse(gdb.Breakpoint):
    def __init__(self, address, name):
        super().__init__("*%#x" % address)
        self.line = "PARSE %s\n" % name

    def stop(self):
        out.write(self.line)
        return os.path.exists("/trace/stop")  # the recorder is done with forms


class Reduce(gdb.Breakpoint):
    def __init__(self, address, table, index, name):
        super().__init__("*%#x" % address)
        self.index, self.table, self.name = "$" + index[1:], "$" + table[1:], name

    def stop(self):
        if self.table:
            at = int(gdb.parse_and_eval(self.table)) & 0xFFFFFFFFFFFFFFFF
            lengths = gdb.selected_inferior().read_memory(at, 8192).tobytes()
            with open("/trace/lengths-%s.txt" % self.name, "w") as f:
                f.write(" ".join(map(str, lengths)))
            self.table = None
        out.write("%d\n" % (int(gdb.parse_and_eval(self.index)) & 0xFFFF))
        return False


for name in ("MYSQLparse", "ORAparse"):
    ((start, size),) = functions(name + "P3THD")
    address, table, index = reduction(name, start, size)
    Parse(start, name)
    Reduce(address, table, index, name)
go_on()
