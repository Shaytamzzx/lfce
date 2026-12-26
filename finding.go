package main

// Finding is one problem lfce found in a config file.
// Every checker returns findings in this shape, so the report
// printer never has to parse checker-specific text.
type Finding struct {
	Line       int
	Column     int
	Text       string
	Message    string
	Suggestion string
}
