package lint

import "strings"

func classifyImport(module string, path string) int {

	if module != "" && strings.HasPrefix(path, module+"/") == true {
		return groupProject
	} else {

		first := path

		if index := strings.Index(path, "/"); index >= 0 {
			first = path[:index]
		}

		if strings.Contains(first, ".") == true {
			return groupThird
		} else {
			return groupStdlib
		}

	}

}
