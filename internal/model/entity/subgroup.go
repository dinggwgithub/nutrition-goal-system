package entity

type Subgroup struct {
	Age           int
	MaleCount     int
	FemaleCount   int
	ActivityLevel int
}

func (s *Subgroup) TotalCount() int {
	return s.MaleCount + s.FemaleCount
}
