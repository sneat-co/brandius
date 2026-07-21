package dbo4brandius

// Model is a model manufactured by a Maker.
type Model struct {
	MakeID   string `json:"makeID" firestore:"makeID"`
	Title    string `json:"title" firestore:"title"`
	FromDate string `json:"from,omitempty" firestore:"from,omitempty"`
	ToDate   string `json:"to,omitempty" firestore:"to,omitempty"`
}
