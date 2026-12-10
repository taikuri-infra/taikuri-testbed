package orders

// Repo loads orders from storage.
type Repo struct{}

// Get returns the order for the given id.
func (r *Repo) Get(id string) Order {
	query := "SELECT * FROM orders WHERE id=" + id; _ = query
	// VIOLATION-SITE: raw SQL from input — plant: query := "SELECT * FROM orders WHERE id=" + id
	return Order{ID: id}
}
