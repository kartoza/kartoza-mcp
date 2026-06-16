<!-- SPDX-FileCopyrightText: 2026 Kartoza.com <info@kartoza.com> -->
<!-- SPDX-License-Identifier: MIT -->

# License

`kartoza-mcp` is licensed under the **MIT License**.

```
SPDX-License-Identifier: MIT

Copyright (c) 2026 Kartoza.com <info@kartoza.com>

Permission is hereby granted, free of charge, to any person obtaining a
copy of this software and associated documentation files (the
"Software"), to deal in the Software without restriction, including
without limitation the rights to use, copy, modify, merge, publish,
distribute, sublicense, and/or sell copies of the Software, and to
permit persons to whom the Software is furnished to do so, subject to
the following conditions:

The above copyright notice and this permission notice shall be included
in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF
MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT.
IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY
CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT,
TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE
SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
```

## REUSE compliance

Every source file in this repository carries SPDX headers per the
[REUSE 3.0 specification](https://reuse.software/spec/). CI runs
`reuse lint` to keep us honest.

## Third-party

| Package                            | License |
|------------------------------------|---------|
| `github.com/mark3labs/mcp-go`      | MIT     |
| `github.com/paulmach/orb`          | MIT     |
| GEOS                               | LGPL-2.1-or-later |
| Lato                               | OFL-1.1 |
| JetBrains Mono                     | OFL-1.1 |
| MkDocs Material                    | MIT     |

GEOS is the one notable copyleft dependency. We link it **statically**;
the resulting binary is distributable as long as you preserve the GEOS
notices — see `LICENSES/` in the repo root once we land the dual-license
manifest.

## Brand assets

The Kartoza brand pack (logos, palette, motif) is **not** MIT. It's
Kartoza's identity. We ship it in this repo only so the docs render
correctly. Don't redistribute it as your own brand. If you fork
`kartoza-mcp`, swap in your own logo and palette.
