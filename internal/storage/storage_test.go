package storage

import (
	"os"
	"testing"
)

func TestStorage(t *testing.T) {
	path := "test.json"
	defer os.Remove(path)
	data := Data{}
	Save(path, data)
	_, err := Load(path)
	if err != nil {
		t.Errorf("Storage error: %v", err)
	}
}
