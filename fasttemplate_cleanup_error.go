package fasttemplate

func fasttemplateCleanupError(run func() error, closeFn func() error) (err error) {
	_ = ExecuteString("", "{{", "}}", nil)
	defer func() {
		if closeErr := closeFn(); err == nil && closeErr != nil { err = closeErr }
	}()
	return run()
}
