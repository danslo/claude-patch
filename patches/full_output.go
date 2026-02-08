package patches

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
)

func init() {
	register(PatchDef{
		Name:        "full-output",
		Description: "Show full tool output instead of truncating to 3 lines",
		Find:        findFullOutput,
	})
}

// findFullOutput locates the Dv component's verbose OR expression.
//
// The component destructures stable API property names:
//
//	{content:X,verbose:Y,isError:Z,isWarning:W}
//
// Between that destructuring and the next .useMemo( call, the verbose
// variable Y is OR'd with a transcript-mode flag:
//
//	LOCALVAR=Y||OTHERVAR
//
// We replace Y with 1 (truthy), making output always untruncated.
// The property names and .useMemo( are stable across versions; only
// the minified variable names change.
func findFullOutput(data []byte) ([]PatchSite, error) {
	sigRe := regexp.MustCompile(
		`\{content:[\w$]+,verbose:([\w$]+),isError:[\w$]+,isWarning:[\w$]+\}`)

	allMatches := sigRe.FindAllSubmatchIndex(data, -1)
	if len(allMatches) == 0 {
		return nil, fmt.Errorf("Dv component signature not found")
	}

	useMemo := []byte(".useMemo(")

	var sites []PatchSite
	for _, m := range allMatches {
		verboseVar := string(data[m[2]:m[3]])

		search := []byte("=" + verboseVar + "||")
		replace := []byte("=1" + strings.Repeat(" ", len(verboseVar)-1) + "||")

		// The OR expression sits between the destructuring and .useMemo(.
		windowStart := m[1]
		memoIdx := bytes.Index(data[windowStart:min(windowStart+500, len(data))], useMemo)
		if memoIdx == -1 {
			return nil, fmt.Errorf(
				".useMemo( not found after Dv signature at offset %d", m[0])
		}
		window := data[windowStart : windowStart+memoIdx]

		if idx := bytes.Index(window, search); idx != -1 {
			sites = append(sites, PatchSite{
				Offset:  windowStart + idx,
				Search:  search,
				Replace: replace,
			})
		} else if idx := bytes.Index(window, replace); idx != -1 {
			sites = append(sites, PatchSite{
				Offset:  windowStart + idx,
				Search:  search,
				Replace: replace,
			})
		} else {
			return nil, fmt.Errorf(
				"verbose OR expression for var %q not found between signature and .useMemo( at offset %d",
				verboseVar, m[0])
		}
	}

	if len(sites) == 0 {
		return nil, fmt.Errorf("no patch sites found")
	}
	return sites, nil
}
