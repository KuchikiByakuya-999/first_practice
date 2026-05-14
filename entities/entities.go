package entities

type MediaSource struct {
	ID         int    `db:"id"`
	FullName   string `db:"full_name"`
	URL        string `db:"url"`
	TrustLevel string `db:"trust_level"`
	IsBlocked  bool   `db:"is_blocked"`
}

type Publication struct {
	ID       int    `db:"id"`
	Title    string `db:"title"`
	URL      string `db:"url"`
	SourceID int    `db:"source_id"`
	Status   string `db:"status"`
}

type Incident struct {
	ID            int    `db:"id"`
	Category      string `db:"category"`
	Description   string `db:"descript"`
	Severity      string `db:"severity"`
	PublicationID int    `db:"publication_id"`
}
