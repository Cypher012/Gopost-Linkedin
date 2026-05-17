package projectanalysis

type Language string

const (
	Go         Language = "Go"
	TypeScript Language = "TypeScript"
	JavaScript Language = "JavaScript"
	Python     Language = "Python"
	Rust       Language = "Rust"
	Java       Language = "Java"
	Kotlin     Language = "Kotlin"
	PHP        Language = "PHP"
	Ruby       Language = "Ruby"
)

func (l Language) String() string {
	return string(l)
}
