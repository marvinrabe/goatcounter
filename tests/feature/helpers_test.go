package feature_test

import "go.laravel.com/laraveltest"

func laravelEnv(pairs ...string) laraveltest.Option {
	env := map[string]string{}
	for i := 0; i+1 < len(pairs); i += 2 {
		env[pairs[i]] = pairs[i+1]
	}
	return laraveltest.Env(env)
}
