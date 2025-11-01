package mediabase

type Interface interface {
	UploadProofOfTransactionAsset(string, string) (string, error)
	DeleteProofOfTransactionAsset(string, string, string) error

	UploadProfilePictureAsset(string, string) (string, error)
	DeleteProfilePictureAsset(string, string, string) error
}
