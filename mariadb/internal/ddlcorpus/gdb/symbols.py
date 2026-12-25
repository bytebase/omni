# Names code addresses of the server: gdb runs this on the server's binary and
# its symbols, with no process, once for all the servers of a recording, since
# the symbols take over a gigabyte once read. It reads /trace/ask.txt, a line a
# request, and answers each in /trace/names.txt:
#
#   <id> <address in hex>, as the binary numbers it
#   <id>\t<function>\t<file>\t<line>    the innermost, then each it is inlined in
#   <id>\t<function>\t<file>            the function the call at the address calls
#   <id>
#
# A function whose last act is a call may jump there and leave the stack, as
# open_table_error leaves for my_error. The call it was called by still names it.
import struct

import gdb
import time


def innermost(pc):
    """The innermost function at an address, inlined ones among them."""
    block = gdb.block_for_pc(pc)
    while block is not None and block.function is None:
        block = block.superblock
    return block


def key(block):
    return (block.function.name, block.start, block.end)


files = {}  # a function's block -> own_file's answer


def own_lines(block, pc):
    """The lines the function has near an address, nearest before it first:
    the line table's entries that no function inlined in it takes."""
    back = forth = gdb.find_pc_line(pc)
    for _ in range(300):
        for sal in (back, forth):
            if sal.symtab and sal.line:
                at = innermost(sal.pc)
                if at is not None and key(at) == key(block):
                    yield sal
        back = gdb.find_pc_line(max(back.pc - 1, 0))
        forth = gdb.find_pc_line((forth.last or forth.pc) + 1)


def own_file(block, pc):
    """The file a function is written in: that of most of its lines. A
    release built with link-time optimization gives a function no file, and
    some of a header's lines count as the function they are inlined in."""
    if key(block) not in files:
        seen = {}
        for sal in own_lines(block, pc):
            seen[sal.symtab.filename] = seen.get(sal.symtab.filename, 0) + 1
        files[key(block)] = max(seen, key=seen.get) if seen else "?"
    return files[key(block)]


def names(pc):
    out, block = [], innermost(pc)
    while block is not None and not block.is_global and not block.is_static:
        if block.function is not None:
            file, line = own_file(block, pc), 0
            if not out:
                line = next((sal.line for sal in own_lines(block, pc) if sal.symtab.filename == file), 0)
            out.append((block.function.name, file, line))
        block = block.superblock
    return out


def called(pc):
    """The function that the call ending at an address calls, where the
    instruction names it."""
    code = bytes(gdb.selected_inferior().read_memory(pc - 4, 5))
    if code[0] != 0xE8:
        return None
    start = pc + 1 + struct.unpack("<i", code[1:])[0]
    block, function = gdb.block_for_pc(start), None
    while block is not None and not block.is_global and not block.is_static:
        if block.function is not None:
            function = block
        block = block.superblock
    if function is None or function.start != start:
        return None
    return function.function.name, own_file(function, start)


answers = open("/trace/names.txt", "w", buffering=1)
gdb.execute("file /usr/sbin/mariadbd")
open("/trace/gdb.ready", "w").close()
asked, rest, open_ = open("/trace/ask.txt"), "", True
while open_:
    rest += asked.read()
    *lines, rest = rest.split("\n")
    for ask in lines:
        id, pc = ask.split()
        found, call = [], None
        try:
            found = names(int(pc, 16))
            call = called(int(pc, 16))
        except (gdb.error, RuntimeError):
            pass
        text = "".join("%s\t%s\t%s\t%d\n" % ((id,) + n) for n in found)
        if call:
            text += "%s\t%s\t%s\n" % ((id,) + call)
        answers.write(text + id + "\n")
    if not lines:
        time.sleep(0.002)
