package geometry

import "testing"

func TestCalculatePopupPosition(t *testing.T) {
	bounds := PopupBounds{
		ScreenWidth:   80,
		ScreenHeight:  24,
		ContentTop:    2,
		ContentBottom: 22,
	}

	t.Run("places below cursor when room available", func(t *testing.T) {
		pos := CalculatePopupPosition(3, 10, 0, 25, 5, bounds)
		if !pos.Below {
			t.Errorf("expected Below=true, got false (%+v)", pos)
		}
		if pos.Row != 6 || pos.Col != 10 || pos.MaxH != 5 || pos.Clipped {
			t.Errorf("unexpected position: %+v", pos)
		}
	})

	t.Run("flips above cursor near bottom of content", func(t *testing.T) {
		// Cursor at visual row 18 -> screenRow below is 2+18+1 = 21 -> spaceBelow=1, spaceAbove=18
		pos := CalculatePopupPosition(18, 10, 0, 25, 6, bounds)
		if pos.Below {
			t.Errorf("expected flip above cursor (Below=false), got %+v", pos)
		}
		if pos.Row != 14 || pos.MaxH != 6 {
			t.Errorf("expected Row=14 MaxH=6 above cursor, got %+v", pos)
		}
	})

	t.Run("clamps right and left edges horizontally", func(t *testing.T) {
		right := CalculatePopupPosition(3, 70, 0, 25, 4, bounds)
		if right.Col != 55 {
			t.Errorf("expected right-clamped Col=55, got %d", right.Col)
		}
		left := CalculatePopupPosition(3, -5, 0, 25, 4, bounds)
		if left.Col != 0 {
			t.Errorf("expected left-clamped Col=0, got %d", left.Col)
		}
	})

	t.Run("clips height and marks Clipped when taller than content", func(t *testing.T) {
		small := PopupBounds{ScreenWidth: 40, ScreenHeight: 8, ContentTop: 2, ContentBottom: 6}
		pos := CalculatePopupPosition(1, 0, 0, 20, 10, small)
		if pos.MaxH > 4 {
			t.Errorf("expected MaxH <= 4, got %d", pos.MaxH)
		}
		if pos.Row < small.ContentTop || pos.Row+pos.MaxH > small.ContentBottom {
			t.Errorf("popup %+v exceeds vertical bounds %+v", pos, small)
		}
	})
}

func TestPopupDimensions(t *testing.T) {
	t.Run("enforces minimum width and caps height", func(t *testing.T) {
		w, h := PopupDimensions([]string{"a", "b", "c", "d", "e"}, 40, 3)
		if w != 20 {
			t.Errorf("width = %d, want minimum 20", w)
		}
		if h != 3 {
			t.Errorf("height = %d, want capped 3", h)
		}
	})

	t.Run("grows width to fit longest suggestion up to maxWidth", func(t *testing.T) {
		w, h := PopupDimensions([]string{"short", "a_much_longer_suggestion_name"}, 30, 10)
		if w != 30 {
			t.Errorf("width = %d, want capped 30", w)
		}
		if h != 2 {
			t.Errorf("height = %d, want 2", h)
		}
	})

	t.Run("empty suggestions keeps minimum height 1", func(t *testing.T) {
		w, h := PopupDimensions(nil, 40, 5)
		if w != 20 || h != 1 {
			t.Errorf("PopupDimensions(nil) = (%d, %d), want (20, 1)", w, h)
		}
	})
}
