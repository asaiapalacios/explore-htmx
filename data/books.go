package data

type Book struct {
	ID     string
	Title  string
	Author string
}

var Books = []Book{
	{ID: "1", Title: "The Final Empire", Author: "Brandon Sanderson"},
	{ID: "2", Title: "The Way of Kings", Author: "Brandon Sanderson"},
}
