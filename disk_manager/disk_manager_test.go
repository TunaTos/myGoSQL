package diskmanager

import (
	"os"
	"testing"
)

func TestNewDiskManager_CreatesNewFile(t *testing.T) {
	fileName := "test_myFile.db"

	defer os.Remove(fileName)

	dm, err := NewDiskManager(fileName)

	if err != nil {
		t.Fatalf("NewDiskManager() 실패: %v", err)
	}
	defer dm.file.Close()

	if got, want := dm.GetNumPage(), uint32(0); got != want {
		t.Errorf("GetNumPage() = %d, want %d", got, want)
	}

	if got, want := dm.GetFile().Name(), fileName; got != want {
		t.Errorf("GetFile().Name() = %s, want %s", got, want)
	}
}
