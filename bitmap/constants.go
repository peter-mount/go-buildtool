package bitmap

const (
	// IsBitmapType marker method attached to a type to indicate it's a bitmap.
	// We use this so we do not use an interface, as that's not usable when we generate code
	IsBitmapType = "_is_bitmap_type_"
)
