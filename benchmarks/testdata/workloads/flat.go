package stringcheck

type Flat struct {
	Id        string `json:"id" validate:"required,uuid4" valid:"required,uuidv4"`
	Name      string `json:"name" validate:"required" valid:"required"`
	Email     string `json:"email" validate:"required,email" valid:"required,email"`
	Age       int    `json:"age" validate:"required,min=18,max=100" valid:"required,range(18|100)"`
	Isbn      string `json:"isbn" validate:"required,isbn10" valid:"required,isbn10"`
	Address   string `json:"address" validate:"required" valid:"required"`
	City      string `json:"city" validate:"required,oneof='New York' 'Los Angeles' Chicago Houston Phoenix" valid:"required,in(New York|Los Angeles|Chicago|Houston|Phoenix)"`
	State     string `json:"state" validate:"required" valid:"required"`
	ZipCode   string `json:"zipCode" validate:"required" valid:"required"`
	Country   string `json:"country" validate:"required" valid:"required"`
	Website   string `json:"website" validate:"required,url" valid:"required,url"`
	CreatedAt string `json:"createdAt" validate:"required" valid:"required"`
}
