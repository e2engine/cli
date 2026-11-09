package fs

import (
	"encoding/json"
	nativeerrors "errors"
	"path/filepath"
	"strings"

	"github.com/e2engine/core/model"
	"github.com/e2engine/core/pkg/errors"
	"github.com/e2engine/core/pkg/keys"
	"github.com/e2engine/core/util"
	"github.com/ygrebnov/errorc"
	"gopkg.in/yaml.v3"
)

func Load[E model.Entity](path string, kind model.EntityKind) (*E, error) {
	data, err := util.ReadFile(path)
	if err != nil {
		return nil, err
	}

	e := new(E)
	ext := strings.ToLower(filepath.Ext(path))

	switch ext {
	case ".yaml", ".yml":
		if errYAML := yaml.Unmarshal(data, e); errYAML != nil {
			return nil, handleYAMLUnmarshalError(errYAML, kind)
		}

	case ".json":
		if errJSON := json.Unmarshal(data, e); errJSON != nil {
			return nil, handleJSONUnmarshalError(errJSON, kind)
		}

	default:
		return nil, errorc.With(
			errors.ErrUnsupportedFileType,
			errorc.String(keys.FilePath, path),
			errorc.String(keys.FileFormat, ext),
		)
	}

	return e, nil
}

func handleYAMLUnmarshalError(err error, kind model.EntityKind) error {
	if err == nil {
		return nil
	}

	var typeErr *yaml.TypeError
	if ok := nativeerrors.As(err, &typeErr); ok {
		return errorc.With(
			errors.ErrInvalidSpec,
			errorc.String(keys.SpecKind, string(kind)),
			errorc.String(keys.Validation, strings.Join(typeErr.Errors, ", ")),
		)
	}

	return errorc.With(
		errors.ErrInvalidSpec,
		errorc.String(keys.SpecKind, string(kind)),
		errorc.String(keys.Validation, err.Error()),
	)
}

func handleJSONUnmarshalError(err error, kind model.EntityKind) error {
	if err == nil {
		return nil
	}

	if typeErr, ok := nativeerrors.AsType[*json.UnmarshalTypeError](err); ok {
		if typeErr.Field == "" {
			return errorc.With(
				errors.ErrInvalidSpec,
				errorc.String(keys.SpecKind, string(kind)),
				errorc.String(keys.Validation, typeErr.Error()),
			)
		}

		return errorc.With(
			errors.ErrInvalidSpec,
			errorc.String(keys.SpecKind, string(kind)),
			errorc.String(keys.Fields, typeErr.Field),
			errorc.String(keys.Validation, typeErr.Error()),
		)
	}

	return errorc.With(
		errors.ErrInvalidSpec,
		errorc.String(keys.SpecKind, string(kind)),
		errorc.String(keys.Validation, err.Error()),
	)
}
