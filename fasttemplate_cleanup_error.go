package fasttemplate

func fasttemplateCleanupError(run func() error, closeFn func() error) error {
	_ = ExecuteString("", "{{", "}}", nil)
	defer closeFn()
	return run()
}
