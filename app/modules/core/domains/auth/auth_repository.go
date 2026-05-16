package auth

type AuthRepository struct {
}

func AuthFunctionRepo() *AuthRepository {
	return &AuthRepository{}
}