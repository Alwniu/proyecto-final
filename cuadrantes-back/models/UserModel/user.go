package UserModel

type LoginInput struct {
	Id              int    `json:"id"`
	Email           string `json:"email"`
	Nombre_completo string `json:"nombre_completo"`
	Password        string `json:"password"`
	Id_rol          int    `json:"id_rol"`
}
