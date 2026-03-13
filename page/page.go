package page

import "encoding/binary"

const PageSize = 16 * 1024 // 16KB

type PageType uint16

const (
	PageTypeLeaf     PageType = iota // 0: B+Tree Leaf 노드 (실제 데이터)
	PageTypeInternal                 // 1: B+Tree Internal 노드 (라우팅용)
	PageTypeCatalog                  // 2: 스키마 정보 저장
)

// Header 각 필드의 시작 위치 (byte offset)
const (
	offsetPageID     = 0  // 4 bytes: Page 번호
	offsetPageType   = 4  // 2 bytes: Leaf | Internal | Catalog
	offsetLevel      = 6  // 2 bytes: B+Tree 레벨 (0 = Leaf)
	offsetHeapTop    = 8  // 2 bytes: 다음 레코드 삽입 위치
	offsetPrevPageID = 10 // 4 bytes: 이전 Leaf 페이지 ID
	offsetNextPageID = 14 // 4 bytes: 다음 Leaf 페이지 ID
	HeaderSize       = 18 // Header 전체 크기 (18 bytes)
)

type Page struct {
	Data [PageSize]byte
}

func NewPage() *Page {
	p := &Page{}
	p.SetHeapTop(HeaderSize)
	return p
}

func (p *Page) GetPageID() uint32 {
	return binary.LittleEndian.Uint32(p.Data[offsetPageID:])
}

func (p *Page) SetPageID(id uint32) {
	binary.LittleEndian.PutUint32(p.Data[offsetPageID:], id)
}

func (p *Page) GetPageType() PageType {
	return PageType(binary.LittleEndian.Uint16(p.Data[offsetPageType:]))
}

func (p *Page) SetPageType(pageType PageType) {
	binary.LittleEndian.PutUint16(p.Data[offsetPageType:], uint16(pageType))
}

func (p *Page) GetLevel() uint16 {
	return binary.LittleEndian.Uint16(p.Data[offsetLevel:])
}

func (p *Page) SetLevel(level uint16) {
	binary.LittleEndian.PutUint16(p.Data[offsetLevel:], level)
}

func (p *Page) GetHeapTop() uint16 {
	return binary.LittleEndian.Uint16(p.Data[offsetHeapTop:])
}

func (p *Page) SetHeapTop(top uint16) {
	binary.LittleEndian.PutUint16(p.Data[offsetHeapTop:], top)
}

func (p *Page) GetPrevPageID() uint32 {
	return binary.LittleEndian.Uint32(p.Data[offsetPrevPageID:])
}

func (p *Page) SetPrevPageID(id uint32) {
	binary.LittleEndian.PutUint32(p.Data[offsetPrevPageID:], id)
}

func (p *Page) GetNextPageID() uint32 {
	return binary.LittleEndian.Uint32(p.Data[offsetNextPageID:])
}

func (p *Page) SetNextPageID(id uint32) {
	binary.LittleEndian.PutUint32(p.Data[offsetNextPageID:], id)
}

func (p *Page) IsLeaf() bool {
	return p.GetLevel() == 0
}

func (p *Page) FreeSpace() uint16 {
	return uint16(PageSize) - p.GetHeapTop()
}
