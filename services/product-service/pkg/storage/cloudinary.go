package storage

import (
	"context"
	"mime/multipart"
	"os"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

type CloudinaryService struct {
	cld *cloudinary.Cloudinary
}

func NewCloudinary() (*CloudinaryService, error) {

	cld, err := cloudinary.NewFromParams(
		os.Getenv("CLOUDINARY_CLOUD_NAME"),
		os.Getenv("CLOUDINARY_API_KEY"),
		os.Getenv("CLOUDINARY_API_SECRET"),
	)

	if err != nil {
		return nil, err
	}

	return &CloudinaryService{
		cld: cld,
	}, nil
}

func (c *CloudinaryService) Upload(file multipart.File) (string, string, error) {

	ctx := context.Background()

	uploadResult, err := c.cld.Upload.Upload(
		ctx,
		file,
		uploader.UploadParams{
			Folder: "products",
		},
	)

	if err != nil {
		return "", "", err
	}

	original := uploadResult.SecureURL

	thumbnail := "https://res.cloudinary.com/" +
		os.Getenv("CLOUDINARY_CLOUD_NAME") +
		"/image/upload/w_300,h_300,c_fill/" +
		uploadResult.PublicID

	return original, thumbnail, nil
}
