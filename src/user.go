package src

type User struct {
	ID   string
	Name string
	Msg  chan string
}

func newUser(id, name string) *User {
	return &User{
		ID:   id,
		Name: name,
		Msg:  make(chan string),
	}
}

var users = make(map[string]*User)

func AddUser(id string) *User {
	if _, exists := users[id]; exists {
		return nil // User already exists
	}

	user := newUser(id, id)
	users[id] = user
	return user
}

func GetUser(id string) *User {
	if user, exists := users[id]; exists {
		return user
	}

	return nil // User not found
}

func RemoveUser(id string) {
	close(users[id].Msg) // Close the message channel for the user
	delete(users, id)
}

func Users() map[string]*User {
	return users
}
