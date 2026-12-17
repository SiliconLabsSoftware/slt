# `slt launch --list` text columns share one width

Text `slt launch --list` prints `launchId`, `packageId`, `packageVersion`, `label`, and `packagePath` as a row table. Each column width is the longest cell in that column, including the header, plus the same gap used by `slt list`. The header and every data row use those widths. The last column is not padded. The table does not use tabs and does not wrap to the terminal width.

`--json` still prints the launch item records. `--min` still prints unique launch ids in list order, comma-separated, or a JSON array with `--json`. An empty text list still prints `No launch items found in installed packages.`
