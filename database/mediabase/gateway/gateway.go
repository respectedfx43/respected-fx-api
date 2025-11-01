package gateway

import (
	"rfx/database/mediabase"
	"rfx/database/mediabase/cloudinary"
)

type TYPE string

const (
	CLOUDINARY TYPE = "cloudinary"
)

func ConnectMediabase(options TYPE, mbConfig map[string]string) (mediabase.Interface, error) {
	switch options {
	case CLOUDINARY:
		return cloudinary.NewCloudinaryConnection(mbConfig)
	}
	return nil, nil
}
