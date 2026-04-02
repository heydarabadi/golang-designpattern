package main

import "strings"

type Storage interface {
	Save(name string, data []byte) error
}

type LocalStorage struct{}

func (l LocalStorage) Save(name string, data []byte) error {
	println("saving file locally:", name)
	return nil
}

type S3Storage struct{}

func (s S3Storage) Save(name string, data []byte) error {
	println("saving file s3:", name)
	return nil
}

type StorageFactory interface {
	Create() Storage
}

type LocalFactory struct{}

func (l LocalFactory) Create() Storage {
	return LocalStorage{}
}

type S3Factory struct{}

func (s S3Factory) Create() Storage {
	return S3Storage{}
}

func GetFactory(provider string) StorageFactory {
	switch strings.TrimSpace(strings.ToLower(provider)) {
	case "s3":
		return S3Factory{}
	case "local":
		return LocalFactory{}
	}
	return nil
}

func main() {
	var key string = "s3"
	var factory = GetFactory(key)

	var s3Object = factory.Create()
	err := s3Object.Save("hello world", []byte("hello world"))
	if err != nil {
		return
	}

	key = "local"
	factory = GetFactory(key)
	var localObject = factory.Create()
	err = localObject.Save("hello world", []byte("hello world"))
	if err != nil {
		return
	}

}
