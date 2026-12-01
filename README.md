# Retail Sales Import

Double-click the Windows executable or macOS app, then choose the folder containing your sales exports. The app writes `reail_sales.csv` (no header) into that folder. A successful run replaces any previous output. Canceling the picker doesn't change anything.

## Build

From macOS or WSL, run `make` with Go 1.22 or newer. There are no external Go dependencies. The builds are in `dist/`:

| Platform | File |
| --- | --- |
| Windows (64-bit x86) | `retail-sales-windows-amd64.exe` |
| macOS (Apple silicon) | `retail-sales-macos-arm64.tar.gz` |
| macOS (Intel) | `retail-sales-macos-amd64.tar.gz` |

On macOS, extract the archive and open `Retail Sales Import.app`. The app is not notarized. On Windows, you can also build with PowerShell directly: `go build -ldflags=-H=windowsgui -o retail-sales.exe .`

## Conversion rules

- Files are processed in case-sensitive filename order. `.csv` extensions are recognized regardless of case, and the existing `reail_sales.csv` is ignored as input. IDs start at 1 and advance only for files that produce rows.
- In `21.csv`, rows with the sales channel `Faire: Sell Wholesale` are skipped. For all exports (including OAT), columns B, C, and D are the SKU, quantity, and net sales or revenue.
- Rows with zero or negative quantity, or with negative sales, are skipped. A zero price is allowed. SKU text is preserved, and the unit price is rounded to four decimal places.
- Output column order: ID, order date (last day of the previous month, `YYYYMMDD`), SKU, quantity, unit price, and sale source (uppercase filename without its extension).

Run `go test ./...` to test the CSV conversion without opening the picker.