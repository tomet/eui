package dbg

type Subject uint64

var (
	nextSubjectBit = 1
	
	namesMap = map[Subject]string{}
)

func NewSubject(name string) Subject {
	subject := Subject(1 << nextSubjectBit)
	nextSubjectBit++
	namesMap[subject] = name
	return subject
}

func (s Subject) Name() string {
	return namesMap[s]
}
