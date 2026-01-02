package database

type Test struct {
	ID          string
	References  string
	Tuning      string
	URI         string
	Method      string
	Match1      string
	Match1Or    string
	Match1And   string
	Fail1       string
	Fail2       string
	Summary     string
	HTTPData    string
	Headers     string
}

type Database struct {
	Tests      []*Test
	CGIDirs    []string
	AdminDirs  []string
	ImageDirs  []string
	Variables  map[string]string
}

func NewDatabase() *Database {
	return &Database{
		Tests:     make([]*Test, 0),
		CGIDirs:   make([]string, 0),
		AdminDirs: make([]string, 0),
		ImageDirs: make([]string, 0),
		Variables: make(map[string]string),
	}
}
