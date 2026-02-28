package httpx

type CreateAccountRequest struct {
	FirstName string
	LastName  string
	Email     string
	Password  string
}

type LoginRequest struct {
	Email    string
	Password string
}

type CreateExpenseCategoryRequest struct {
	Name        string
	Description string
}
