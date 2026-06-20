package main

import (
	"errors"
	"math/rand"
)

const DefaultCharset = "abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"

var (
	ErrBadLength    = errors.New("length must be between 1 and 256")
	ErrEmptyCharset = errors.New("charset must not be empty")
	ErrBadCount     = errors.New("count must be between 1 and 1000")
)

func Generate(length int, charset string, seed int64) (string, error) {
	passwords, err := GenerateMany(1, length, charset, seed)
	if err != nil {
		return "", err
	}
	return passwords[0], nil
}

func GenerateMany(count, length int, charset string, seed int64) ([]string, error) {
	if length < 1 || length > 256 {
		return nil, ErrBadLength
	}
	if charset == "" {
		return nil, ErrEmptyCharset
	}
	if count < 1 || count > 1000 {
		return nil, ErrBadCount
	}
	runes := []rune(charset)
	if len(runes) == 0 {
		return nil, ErrEmptyCharset
	}
	rng := rand.New(rand.NewSource(seed))
	out := make([]string, count)
	for i := range out {
		buf := make([]rune, length)
		for j := range buf {
			buf[j] = runes[rng.Intn(len(runes))]
		}
		out[i] = string(buf)
	}
	return out, nil
}
