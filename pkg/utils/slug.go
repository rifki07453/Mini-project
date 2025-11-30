package utils

import (
	"strings"
	"regexp"
)

func GenerateSlug(input string) string {
	// Convert to lower case
	slug := strings.ToLower(input)
	// Replace spaces with hyphens
	slug = strings.ReplaceAll(slug, " ", "-")
	// Remove non-alphanumeric characters
	reg, _ := regexp.Compile("[^a-z0-9-]+")
	slug = reg.ReplaceAllString(slug, "")
	return slug
}
