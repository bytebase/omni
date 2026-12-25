# What sites.py and forms.py share: gdb attached to a running server of the
# release build, with no symbols read, since they take over a gigabyte on some
# releases. /omni-symbols.txt, which the image holds, lists the few functions
# the two need, as nm writes them.
import gdb

for setting in ("pagination off", "height 0", "width 0", "print thread-events off"):
    gdb.execute("set " + setting)
# The server's own signals are its own: a crash is for its handler to log.
gdb.execute("handle all nostop noprint pass")


def load_address():
    with open("/proc/%d/maps" % gdb.selected_inferior().pid) as maps:
        for line in maps:
            if line.rstrip().endswith(("/mariadbd", "/mysqld")):
                return int(line.split("-")[0], 16)
    raise gdb.GdbError("the server's binary is not mapped")


base = load_address()


def functions(part, optional=False):
    """The address and size of each function whose symbol holds part. A
    release may lack an optional one."""
    found = []
    with open("/omni-symbols.txt") as symbols:
        for line in symbols:
            f = line.split()
            if len(f) == 4 and part in f[3] and not f[3].endswith(".cold"):
                found.append((base + int(f[0], 16), int(f[1], 16)))
    if not found and not optional:
        raise gdb.GdbError("no function " + part)
    return found


def go_on():
    """Lets the server run until a breakpoint stops it for good."""
    open("/trace/gdb.ready", "w").close()
    gdb.execute("continue")
    gdb.execute("delete")
    gdb.execute("detach")
