package handler

const (
	loggedUserID     = 1
	validOrderNumber = "12345678903"
)

type MockLogger struct {
	errors []string
}

func (l *MockLogger) Info(string)  {}
func (l *MockLogger) Debug(string) {}
func (l *MockLogger) Error(msg string) {
	l.errors = append(l.errors, msg)
}
