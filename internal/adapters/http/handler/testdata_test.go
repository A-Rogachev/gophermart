package handler

const skipTestMessage = "=================== skipping test in short mode"

const loggedUserID = 1
const validOrderNumber = "12345678903"

type MockLogger struct {
	errors []string
}

func (l *MockLogger) Info(string)  {}
func (l *MockLogger) Debug(string) {}
func (l *MockLogger) Error(msg string) {
	l.errors = append(l.errors, msg)
}
