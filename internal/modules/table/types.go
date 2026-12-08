package table

import "coffeeshop/internal/modules/table/internal"

// TableRef adalah meja yang sedang dipakai session berjalan. Alias supaya
// pemanggil tidak perlu mengimpor internal/ (yang memang tidak boleh).
type TableRef = internal.TableRef
