package http

import (
	config_secrets "github.com/UiP9AV6Y/go-config-secrets"
	"github.com/prometheus/common/config"
)

func HeaderSecretReaders(h map[string]config.Header, sec config.SecretManager) map[string][]config.SecretReader {
	s := make(map[string][]config.SecretReader, len(h))
	for k, data := range h {
		c := len(data.Values) + len(data.Secrets) + len(data.Files)
		if c == 0 {
			continue
		}

		vs := make([]config.SecretReader, 0, c)
		for _, v := range data.Values {
			if v != "" {
				vs = append(vs, config.NewInlineSecret(v))
			}
		}
		for _, v := range data.Files {
			if v != "" {
				vs = append(vs, config.NewFileSecret(v))
			}
		}
		for _, v := range data.Secrets {
			if v != "" {
				vs = append(vs, config_secrets.NewRefSecret(string(v), sec))
			}
		}

		s[k] = vs
	}

	return s
}

func BasicAuthSecretReader(a *config.BasicAuth, sec config.SecretManager) (config.SecretReader, config.SecretReader) {
	if a == nil {
		return nil, nil
	}

	return newSecretReader(a.Username, a.UsernameFile, a.UsernameRef, sec),
		newSecretReader(string(a.Password), a.PasswordFile, a.PasswordRef, sec)
}

func AuthorizationSecretReader(a *config.Authorization, sec config.SecretManager) config.SecretReader {
	if a == nil {
		return nil
	}

	return newSecretReader(string(a.Credentials), a.CredentialsFile, a.CredentialsRef, sec)
}

func newSecretReader(value, file, ref string, sec config.SecretManager) config.SecretReader {
	if value != "" {
		return config.NewInlineSecret(value)
	}

	if file != "" {
		return config.NewFileSecret(file)
	}

	if ref != "" {
		return config_secrets.NewRefSecret(ref, sec)
	}

	return nil
}
