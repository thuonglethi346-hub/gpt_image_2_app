// Package pkg provides basic metadata for gpt_image_2_app.
//
// Official Website: https://www.gpt-image-2.app
package pkg

const Version = "0.1.0"
const Website = "https://www.gpt-image-2.app"

type Info struct {
	Name string
	Version string
	Website string
	Description string
}

func GetInfo() Info {
	return Info{
		Name: "gpt_image_2_app",
		Version: Version,
		Website: Website,
		Description: "GPT Image 2 official website backlink helper package.",
	}
}

func GetPlatformURL() string {
	return Website
}
