package log

import (
	"fmt"
	"os"
	"time"

	"github.com/gookit/color"
)

func GetTime() string {
	return time.Now().Format("15:04:05")
}

func LogError(format string, content ...any) {
	color.Printf("<fg=81e0f7>[</><fg=7851a9>%v</><fg=81e0f7>]</><fg=81e0f7>[</><fg=ff0033>!</><fg=81e0f7>] </><fg=ff0000>%v\n</>", GetTime(), fmt.Sprintf(format, content...))
}

func LogSuccess(format string, content ...any) {
	color.Printf("<fg=81e0f7>[</><fg=7851a9>%v</><fg=81e0f7>]</><fg=81e0f7>[</><fg=50C878>+</><fg=81e0f7>] </><fg=06D6A0>%v\n</>", GetTime(), fmt.Sprintf(format, content...))
}

func LogJoin(format string, content ...any) {
	color.Printf("<fg=81e0f7>[</><fg=7851a9>%v</><fg=81e0f7>]</><fg=81e0f7>[</><fg=3d85c6>~</><fg=81e0f7>] </><fg=A480CF>%v\n</>", GetTime(), fmt.Sprintf(format, content...))
}

func LogInfo(format string, content ...any) {
	color.Printf("<fg=81e0f7>[</><fg=7851a9>%v</><fg=81e0f7>]</><fg=81e0f7>[</><fg=3d85c6>/</><fg=81e0f7>] </><fg=25e1fa>%v\n</>", GetTime(), fmt.Sprintf(format, content...))
}

func LogInput(format string, content ...any) string {
	var Object string
	color.Printf("<fg=FFB7FF>%v: </>", fmt.Sprintf(format, content...))
	fmt.Scanln(&Object)

	return Object
}

func LogRetryError(format string, content ...any) {
	color.Printf("<fg=EE4B2B>%v\n</>", fmt.Sprintf(format, content...))
}

func LogPanic(format string, content ...any) {
	color.Printf("<fg=EE4B2B>%v\n</>", fmt.Sprintf(format, content...))
	time.Sleep(1 * time.Second)
	os.Exit(0)
}
