package src

type User struct {
	ID   string
	Name string
	Msg  chan string
}

func NewUser(id, name string) *User {
	return &User{
		ID:   id,
		Name: name,
		Msg:  make(chan string),
	}
}

type UserStorge (map[string]*User)

func NewUserStorge() *UserStorge {
	u := make(UserStorge)
	return &u
}

func (u *UserStorge) AddUser(user *User) *User {
	if _, exists := (*u)[user.ID]; exists {
		return nil // User already exists
	}

	(*u)[user.ID] = user
	return user
}

func (u *UserStorge) GetUser(id string) *User {
	if user, exists := (*u)[id]; exists {
		return user
	}

	return nil // User not found
}

func (u *UserStorge) RemoveUser(id string) {
	close((*u)[id].Msg) // Close the message channel for the user
	delete((*u), id)
}

func (u *UserStorge) Users() UserStorge {
	return *u
}
