package report

import "fmt"

func flattenScErr(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("scenario rejected")
}
