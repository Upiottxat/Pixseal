package version

import "fmt"

const Version = "1.0.0"

var UserAgent = fmt.Sprintf("Pixseal/%s", Version)
