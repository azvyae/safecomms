package update

func restart(path string, args, env []string) (int, error) { return child(path, args, env) }
