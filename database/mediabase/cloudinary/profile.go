package cloudinary

import (
	"github.com/cloudinary/cloudinary-go/v2/api"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

func (c *Cloudinary) UploadProfilePictureAsset(email, fName string) (string, error) {
	ctx, cancel := getContext()
	defer cancel()

	ur, err := c.cld.Upload.Upload(ctx, fName, uploader.UploadParams{
		Folder:           "rfx/Accounts" + "/" + email + "/" + "profile",
		UniqueFilename:   api.Bool(false),
		UseFilename:      api.Bool(true),
		FilenameOverride: fName,
		Tags:             []string{"profile-picture"},
		Overwrite:        api.Bool(true),
		// Transformation:   "c_crop,g_center/q_auto/f_auto",
	})

	if err != nil {
		return "", err
	}

	return ur.SecureURL, nil
}

func (c *Cloudinary) DeleteProfilePictureAsset(typ, uid, fName string) error {
	ctx, cancel := getContext()
	defer cancel()

	_, err := c.cld.Upload.Destroy(ctx, uploader.DestroyParams{
		PublicID:   "Spacepair/Account" + "/" + uid + "/" + typ + "/" + fName,
		Invalidate: api.Bool(true),
	})

	if err != nil {
		return err
	}

	return nil
}
