# pg test data

What `pg`'s committed engine answers are judged by and generated from. The
design is `docs/specs/2026-11-11-engine-compatibility-without-servers-design.md`.

- **`pins.tsv`** names each PostgreSQL server by image digest and the source
  tag it was built from. `parser` (18.7) judges `../parser/testdata/compat.tsv`
  and records `pg/parser`'s oracle tapes: it is the release the three files
  below are read from. `default` (17.12) records the tapes of every other
  test that names no role, and moves apart from `parser`. The file's header
  names the other roles.
- **`gram.y`** is `src/backend/parser/gram.y` of
  [postgres/postgres](https://github.com/postgres/postgres) at tag `REL_18_7`
  (commit `f5c41f6681c910b3f69951bf6fb97c6d74605d25`), unchanged: SHA-256
  `7e548b673a1e03eb3a56c5eb9ad92d8e11095fac76e14cb258ca851f58274724`. The
  generated rows of `compat.tsv` are its alternatives and their near-misses.
  A bump of the `parser` pin replaces it with the new tag's.
- **`scan.l`** is `src/backend/parser/scan.l` of the same
  [postgres/postgres](https://github.com/postgres/postgres) commit, unchanged:
  SHA-256 `bf453f1ae3c22b84fea6f8e8bed4fda476b7cfa49b234efbf92ca228234d0293`.
  PostgreSQL's lexer is flex, not a grammar the generator reads. The file
  includes `parser/kwlist.h` from this directory; its other includes are
  PostgreSQL headers outside it.
- **`kwlist.h`** is `src/include/parser/kwlist.h` of the same commit,
  unchanged: SHA-256
  `fdcdf3694513cba63b4016f63032472b686e381bb35f17c5d645bc2f6f1dac16`.
  It is the keyword table `scan.l` uses.
- **`tokens.tsv`** gives the text each terminal of `gram.y` is written as.
  The file is written by hand and cites the committed `scan.l`, the filter
  between the lexer and the grammar (`base_yylex` in
  `src/backend/parser/parser.c`) and the committed `kwlist.h`, all at
  `REL_18_7`. A new release's keywords need rows here.

## License

`gram.y`, `scan.l` and `kwlist.h` are distributed under the PostgreSQL
License, which asks that this notice appear in all copies:

> PostgreSQL Database Management System
> (also known as Postgres, formerly known as Postgres95)
>
> Portions Copyright (c) 1996-2026, PostgreSQL Global Development Group
>
> Portions Copyright (c) 1994, The Regents of the University of California
>
> Permission to use, copy, modify, and distribute this software and its
> documentation for any purpose, without fee, and without a written agreement
> is hereby granted, provided that the above copyright notice and this
> paragraph and the following two paragraphs appear in all copies.
>
> IN NO EVENT SHALL THE UNIVERSITY OF CALIFORNIA BE LIABLE TO ANY PARTY FOR
> DIRECT, INDIRECT, SPECIAL, INCIDENTAL, OR CONSEQUENTIAL DAMAGES, INCLUDING
> LOST PROFITS, ARISING OUT OF THE USE OF THIS SOFTWARE AND ITS
> DOCUMENTATION, EVEN IF THE UNIVERSITY OF CALIFORNIA HAS BEEN ADVISED OF THE
> POSSIBILITY OF SUCH DAMAGE.
>
> THE UNIVERSITY OF CALIFORNIA SPECIFICALLY DISCLAIMS ANY WARRANTIES,
> INCLUDING, BUT NOT LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY
> AND FITNESS FOR A PARTICULAR PURPOSE. THE SOFTWARE PROVIDED HEREUNDER IS
> ON AN "AS IS" BASIS, AND THE UNIVERSITY OF CALIFORNIA HAS NO OBLIGATIONS TO
> PROVIDE MAINTENANCE, SUPPORT, UPDATES, ENHANCEMENTS, OR MODIFICATIONS.

The files are test fixtures read at test time and are not compiled into omni.
