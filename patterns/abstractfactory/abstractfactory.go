package abstractfactory

// User stores and returns a user id.
type User interface {
	Insert(id int)
	Get() int
}

// Department stores and returns a department id.
type Department interface {
	Insert(id int)
	Get() int
}

type sqlUser struct{ id int }

func (u *sqlUser) Insert(id int) { u.id = id }
func (u *sqlUser) Get() int      { return u.id }

type sqlDepartment struct{ id int }

func (d *sqlDepartment) Insert(id int) { d.id = id }
func (d *sqlDepartment) Get() int      { return d.id }

type accessUser struct{ id int }

func (u *accessUser) Insert(id int) { u.id = id }
func (u *accessUser) Get() int      { return u.id }

type accessDepartment struct{ id int }

func (d *accessDepartment) Insert(id int) { d.id = id }
func (d *accessDepartment) Get() int      { return d.id }

// Factory creates a matching User and Department pair.
type Factory interface {
	CreateUser() User
	CreateDepartment() Department
}

type SQLFactory struct{}

func (SQLFactory) CreateUser() User             { return &sqlUser{} }
func (SQLFactory) CreateDepartment() Department { return &sqlDepartment{} }

type AccessFactory struct{}

func (AccessFactory) CreateUser() User             { return &accessUser{} }
func (AccessFactory) CreateDepartment() Department { return &accessDepartment{} }
