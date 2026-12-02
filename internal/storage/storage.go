package storage

import "easyflags/internal/easyflag"

type Storage interface {
	Create(*easyflag.Flag) error
	Retrieve() (*easyflag.Flag, error)
	Delete() error // just deletes it from the db
}
