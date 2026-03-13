package page

import "testing"

func TestNewPage(t *testing.T) {
	p := NewPage()

	if p.GetHeapTop() != HeaderSize {
		t.Errorf("HeapTop이 %d 이어야 하는데 %d 가 나왔어요",
			HeaderSize, p.GetHeapTop())
	}
}

func TestSetGetPageID(t *testing.T) {
	p := NewPage()

	p.SetPageID(123)

	if p.GetPageID() != 123 {
		t.Errorf("PageID가 123 이어야 하는데 %d 가 나왔어요", p.GetPageID())
	}
}

func TestSetGetPageType(t *testing.T) {
	p := NewPage()

	p.SetPageType(PageTypeLeaf)

	if p.GetPageType() != PageTypeLeaf {
		t.Errorf("PageType이 Leaf 이어야 하는데 %v 가 나왔어요", p.GetPageType())
	}
}

func TestIsLeaf(t *testing.T) {
	p := NewPage()

	p.SetLevel(0)
	if !p.IsLeaf() {
		t.Errorf("Level이 0이면 IsLeaf()가 true여야 해요")
	}

	p.SetLevel(1)
	if p.IsLeaf() {
		t.Errorf("Level이 1이면 IsLeaf()가 false여야 해요")
	}
}

func TestFreeSpace(t *testing.T) {
	p := NewPage()

	expected := uint16(PageSize) - uint16(HeaderSize)
	if p.FreeSpace() != expected {
		t.Errorf("FreeSpace가 %d 이어야 하는데 %d 가 나왔어요",
			expected, p.FreeSpace())
	}
}
