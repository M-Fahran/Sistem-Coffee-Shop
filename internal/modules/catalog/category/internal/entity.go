package internal

// Category adalah entitas domain, dipakai hanya di dalam sub-module.
type Category struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}
