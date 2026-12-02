package fs

func isHidden(path string) (bool, error) {
	return isHiddenPlatform(path)
}
