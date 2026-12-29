# Writes the stack of every error a session's diagnostics area takes, which is
# every error a client reads, to /trace/sites.txt: its number, and the address
# of each frame, innermost first, as the binary numbers it. The line is written
# before the server goes on, so it is there when the client has its answer.
#
# RENAME TABLE keeps an error back until it has undone its renames, and then
# raises it again. So an error the handler that keeps them takes is written
# too, its number after a "-".
exec(open("/omni/attached.py").read())

out = open("/trace/sites.txt", "w", buffering=1)


class Raise(gdb.Breakpoint):
    def __init__(self, address, register, mark=""):
        super().__init__("*%#x" % address)
        self.register, self.mark = register, mark

    def stop(self):
        entry = [self.mark + str(int(gdb.parse_and_eval(self.register)) & 0xFFFF)]
        f = gdb.newest_frame()
        while f is not None and len(entry) < 100:
            # A caller's address is the one it goes on at, past its call.
            entry.append("%x" % (f.pc() - base - (len(entry) > 1)))
            f = f.older()
        out.write(" ".join(entry) + "\n")
        return False


for address, _ in functions("16Diagnostics_area16set_error_status"):
    Raise(address, "$esi")  # set_error_status(this, sql_errno, ...)
for address, _ in functions("23Postponed_error_handler16handle_condition", optional=True):
    Raise(address, "$edx", "-")  # handle_condition(this, thd, sql_errno, ...)
go_on()
