package lines

import "strings"

// DefaultIgnoredDirs returns the default directories to ignore.
func DefaultIgnoredDirs() map[string]struct{} {
	return map[string]struct{}{
		"node_modules": {},
		"vendor":       {},
		".git":         {},
		"target":       {},
	}
}

// DefaultIgnoredExtensions returns the default file extensions to ignore.
func DefaultIgnoredExtensions() map[string]struct{} {
	return makeExtensionSet(
		"exe", "dll", "so", "dylib", "msi", "mui", "mun",
		"zip", "tar", "gz", "bz2", "xz",
		"jpg", "jpeg",
		"png", "dng", "heic",
		"gif", "bmp", "webp", "svg", "ico",
		"mp3", "wav", "flac", "ogg", "aac",
		"mp4", "mkv", "avi", "mov", "wmv",
		"pdf", "doc", "docx", "xls", "xlsx",
		"icns", "ttf", "otf", "woff", "woff2",
		"eot", "svgz", "uasset", "plist",
		"url", "pbxproj", "sln",
		"vcxproj", "csproj", "vcproj", "tlog",
		"tmp", "filters", "idb", "lock", "rc",
		"sqlite", "gdb", "node", "rmeta",
		"rlib", "mcmeta", "iml", "map", "natvis",
		"d", "dat_old", "storyboard", "ilk", "ppt",
		"pptx", "odt", "ods", "odp", "odg", "mca",
		"psd", "bin", "jar", "pdb", "dox", "db",
		"schem", "lnk", "mod", "lib", "o", "obj",
		"a", "class", "pyc", "pyo", "whl", "log",
		"in", "dat", "TAG", "repositories", "MF",
	)
}

// IgnoredDirSet builds a directory ignore set from a list of directory names.
func IgnoredDirSet(items ...string) map[string]struct{} {
	return makeStringSet(items...)
}

// IgnoredExtensionSet builds a file extension ignore set from a list of extensions.
// Extensions may be passed with or without a leading dot.
func IgnoredExtensionSet(items ...string) map[string]struct{} {
	return makeExtensionSet(items...)
}

// makeExtensionSet makes a set of file extensions for faster lookup.
// The extensions are stored in lowercase and prefixed with a dot.
// NOTE: Extensions are prefixed with dot to avoid stripping out the dot for every file.
func makeExtensionSet(items ...string) map[string]struct{} {
	set := make(map[string]struct{}, len(items))
	for _, item := range items {
		normalized := strings.TrimPrefix(strings.ToLower(item), ".")
		if normalized == "" {
			continue
		}
		set["."+normalized] = struct{}{}
	}
	return set
}

func makeStringSet(items ...string) map[string]struct{} {
	set := make(map[string]struct{}, len(items))
	for _, item := range items {
		set[item] = struct{}{}
	}
	return set
}
