package unbake_test

import (
	"fmt"

	"github.com/piperland/unbake"
)

func ExampleFix() {
	fmt.Println(unbake.Fix("cafÃ©"))
	fmt.Println(unbake.Fix("Itâ€™s working"))
	fmt.Println(unbake.Fix("東京 — Welcome to the cafÃ©"))
	// Output:
	// café
	// It’s working
	// 東京 — Welcome to the café
}

func ExampleRepair() {
	res, err := unbake.Repair("cafÃƒÂ©", unbake.DefaultOptions())
	if err != nil {
		panic(err)
	}
	fmt.Printf("text=%s changed=%v passes=%d converged=%v\n",
		res.Text, res.Changed, res.Passes, res.Converged)
	// Output:
	// text=café changed=true passes=2 converged=true
}

func ExampleDetect() {
	d := unbake.Detect("FranÃ§ais")
	fmt.Printf("corrupted=%v valid_utf8=%v\n", d.Corrupted, d.ValidUTF8)
	// Output:
	// corrupted=true valid_utf8=true
}
