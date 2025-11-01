package cloudinary

import (
	"context"
	"rfx/database/mediabase"
	"time"

	"github.com/cloudinary/cloudinary-go/v2"
)

type Cloudinary struct {
	cld *cloudinary.Cloudinary
}

func NewCloudinaryConnection(MBConfig map[string]string) (mediabase.Interface, error) {
	cld, err := cloudinary.NewFromParams(MBConfig["CLOUD_NAME"], MBConfig["API_KEY"], MBConfig["API_SECRET"])
	if err != nil {
		panic(err)
	}

	return &Cloudinary{
		cld,
	}, err
}

// Creting context
func getContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 5*time.Minute)
}
