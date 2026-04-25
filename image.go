package ocpi21types

// ImageCategory classifies the purpose of an image.
type ImageCategory string

const (
	ImageCategoryCharger  ImageCategory = "CHARGER"
	ImageCategoryEntrance ImageCategory = "ENTRANCE"
	ImageCategoryLocation ImageCategory = "LOCATION"
	ImageCategoryNetwork  ImageCategory = "NETWORK"
	ImageCategoryOperator ImageCategory = "OPERATOR"
	ImageCategoryOther    ImageCategory = "OTHER"
	ImageCategoryOwner    ImageCategory = "OWNER"
)

// Image represents an image object as defined in OCPI 2.1.1.
type Image struct {
	// URL is the source URL of the image.
	URL URL `json:"url"`

	// Thumbnail is the URL of a smaller version of the image.
	Thumbnail *URL `json:"thumbnail,omitempty"`

	// Category classifies the image's purpose.
	Category ImageCategory `json:"category"`

	// Type is the image file format (e.g. "gif", "jpeg", "png", "svg", "webp").
	Type string `json:"type"`

	// Width is the width in pixels.
	Width *int `json:"width,omitempty"`

	// Height is the height in pixels.
	Height *int `json:"height,omitempty"`
}
