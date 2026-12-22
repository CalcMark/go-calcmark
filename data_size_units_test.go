package calcmark

import (
	"strings"
	"testing"
)

// Storage and network people read GB as 10^9 bytes and GiB as 2^30.
// Usability study SYS-01..03: "1 GB in GiB" was a no-op and "1 Mb in
// bytes" gave 1,048,576. Decision (2026-12-13): split SI and IEC units.
func TestDataSizeUnitsDecimalAndBinary(t *testing.T) {
	cases := []struct{ src, want string }{
		// Decimal bytes.
		{"1 KB in bytes", "1000"},
		{"1 kB in bytes", "1000"},
		{"1 MB in bytes", "1000000"},
		{"1 GB in MB", "1000"},
		{"1 TB in GB", "1000"},
		{"1 PB in TB", "1000"},
		{"1 kilobyte in bytes", "1000"},
		{"1 gigabyte in megabytes", "1000"},
		{"16 gb in mb", "16000"}, // all-lowercase gb/mb stay bytes
		// Binary bytes.
		{"1 KiB in bytes", "1024"},
		{"1 MiB in KiB", "1024"},
		{"1 GiB in MiB", "1024"},
		{"1 TiB in GiB", "1024"},
		{"1 gibibyte in bytes", "1073741824"},
		// Between the two.
		{"1 GB in GiB", "0.931322574615"},
		{"1 GiB in GB", "1.073741824"},
		{"1 TB in TiB", "0.909494701773"},
		// Lowercase b after a capital prefix is bits.
		{"1 Mb in bytes", "125000"},
		{"1 Kb in bits", "1000"},
		{"1 kb in bytes", "1000"}, // all-lowercase kb stays bytes
		{"1 Gb in MB", "125"},
		{"1 Tb in Gb", "1000"},
		{"8 Mb in MB", "1"},
		{"1 Mbit in bytes", "125000"},
		{"1 b in bits", "1"},
		{"1 B in bits", "8"},
		{"1 byte in bits", "8"},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			got := numericOf(t, evalLast(t, c.src))
			assertNear(t, c.src, got, c.want)
		})
	}
}

// Arithmetic across bit and byte forms converts instead of adding the
// raw numbers.
func TestDataSizeArithmeticRespectsCase(t *testing.T) {
	cases := []struct{ src, want string }{
		{"1 MB + 8 Mb", "2"},
		{"(8 Mb + 1 MB) in MB", "2"},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			got := numericOf(t, evalLast(t, c.src))
			assertNear(t, c.src, got, c.want)
		})
	}
	v := evalLast(t, "1 GB - 1 GiB")
	if !strings.HasPrefix(v.String(), "-") {
		t.Errorf("1 GB - 1 GiB = %s, want a negative amount (GiB is larger)", v)
	}
}

// read() and transfer_time() size their input through the same unit
// registry as conversions: GB is 1000 MB, GiB is 1024 MiB, and Gb is bits.
// Before, they used a private 1024-based table and rejected GiB.
func TestDataSizeFunctionsUseRegistry(t *testing.T) {
	cases := []struct{ src, want string }{
		{"read(550 MB, ssd)", "1"},
		{"read(1 GB, ssd)", "1.818"},  // 1000 MB / 550 MB/s
		{"read(1 GiB, ssd)", "1.952"}, // 1073.74 MB / 550 MB/s
		{"read(1 Gb, ssd)", "0.227"},  // 125 MB / 550 MB/s
		{"read(1.1 TB, ssd) in seconds", "2000"},
		{"transfer_time(1 GB, local, gigabit)", "8"},     // 1000 MB / 125 MB/s + ~0.5 ms RTT
		{"transfer_time(1 GiB, local, gigabit)", "8.59"}, // 1073.74 MB / 125 MB/s
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			got := numericOf(t, evalLast(t, c.src))
			assertNear(t, c.src, got, c.want)
		})
	}
}
