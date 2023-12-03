package middleware

import (
	build "github.com/Aran404/Discord-Build-Number"
)

var (
	BuildNumber   string
	SuperProperty string
)

func SetBuildNumber() error {
	if BuildNumber == "" {
		builder, err := build.New("")

		if err != nil {
			return err
		}

		BuildNumber, err = builder.GetBuildNumber()

		if err != nil {
			return err
		}

		SuperProperty = builder.GetSuperProperties()
	}

	return nil
}
