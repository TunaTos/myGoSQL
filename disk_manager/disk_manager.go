package diskmanager

import (
	"fmt"
	"myGoSQL/page"
	"os"
)

const PageSize = 16 * 1024 // 16kb

type DiskManager struct {
	file    *os.File
	numPage uint32 // 현재 파일에 있는 Page 수
}

func (dm DiskManager) GetFile() *os.File {
	return dm.file
}

func (dm DiskManager) GetNumPage() uint32 {
	return dm.numPage
}

func NewDiskManager(fileName string) (*DiskManager, error) {
	file, err := os.OpenFile(fileName, os.O_RDWR|os.O_CREATE, 0666)

	if err != nil {
		return nil, fmt.Errorf("Error in OpenFile %s %w", fileName, err)
	} else {
		return &DiskManager{
			file:    file,
			numPage: 0,
		}, nil
	}
}

// 16kb를 쓴다
func (dm *DiskManager) WritePage(p *page.Page) error {
	offset := int64(p.GetPageID()) * int64(page.PageSize)
	_, err := dm.file.WriteAt(p.Data[:], offset)
	if err != nil {
		return fmt.Errorf("WritePage() failed pageID %d: %w", p.GetPageID(), err)
	}
	return nil
}
