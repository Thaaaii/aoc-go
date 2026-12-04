package solution

type SolutionFunc func() ([2]any, error)

type Days interface {
	GetSolution(day int) ([2]any, error)
	Year() int
}
