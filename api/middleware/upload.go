package middleware

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"rfx/database/mediabase"
	"rfx/log"

	"github.com/gorilla/mux"
)

func HandleUpload(cld mediabase.Interface, serviceLogger log.SLoger) mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// maxBytes := 10 * 1024 * 1024 // 10MB
			// r.Body = http.MaxBytesReader(w, r.Body, int64(maxBytes))
			// err := r.ParseMultipartForm(int64(maxBytes))

			paymentProcessor := r.URL.Query().Get("payment-processor")
			if paymentProcessor == "true" {
				next.ServeHTTP(w, r)
				return
			}

			// // Parse the multipart form data
			err := r.ParseMultipartForm(10 << 20) // 10MB limit
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				serviceLogger.Log.Errorln(err)
				next.ServeHTTP(w, r)
				return
			}

			// Retrieve the files from the form
			files := r.MultipartForm.File["image"]
			if len(files) == 0 {
				serviceLogger.Log.Errorln("No files to upload.")
				next.ServeHTTP(w, r)
				return
			}

			// Loop through and uploadd one by one
			for _, handler := range files {
				// Open the file
				file, err := handler.Open()
				if err != nil {
					http.Error(w, "Unable to open file", http.StatusInternalServerError)
					return
				}
				defer file.Close()

				if handler.Header["Content-Type"][0] == "image/jpeg" || handler.Header["Content-Type"][0] == "image/jpg" || handler.Header["Content-Type"][0] == "image/png" {
					serviceLogger.Log.Infof("Uploaded File: %+v\n", handler.Filename)
					serviceLogger.Log.Infof("File Size: %+v\n", handler.Size/1000/1000)
					serviceLogger.Log.Infof("MIME Header: %+v\n", handler.Header)

					fName := handler.Filename

					// Create a new file in the server to store the uploaded image
					createdFile, err := os.Create(fName)
					if err != nil {
						http.Error(w, "Unable to create file", http.StatusInternalServerError)
						return
					}
					defer createdFile.Close()

					// Copy the uploaded file data to the new file
					_, err = io.Copy(createdFile, file)
					if err != nil {
						http.Error(w, "Unable to copy file data", http.StatusInternalServerError)
						return
					}
					defer os.Remove(fName)

					if r.FormValue("type") == "transactionUpload" {
						// Uplopad the file
						url, err := cld.UploadProofOfTransactionAsset(r.PostForm.Get("email"), fName)
						if err != nil {
							serviceLogger.Log.Errorln(err)
							http.Error(w, "Error uploading file", http.StatusInternalServerError)
						}

						r.PostForm.Add("url", url)
						next.ServeHTTP(w, r)

					} else {
						// Uplopad the file
						fmt.Println("uploading profile photos")
						url, err := cld.UploadProfilePictureAsset(r.PostForm.Get("email"), fName)
						if err != nil {
							serviceLogger.Log.Errorln(err)
							http.Error(w, "Error uploading file", http.StatusInternalServerError)
						}

						switch {
						case strings.Contains(fName, "profile_picture"):
							r.PostForm.Add("profile_picture_url", url)

						case strings.Contains(fName, "valid_id"):
							r.PostForm.Add("valid_id_url", url)

						case strings.Contains(fName, "proof_of_address"):
							r.PostForm.Add("proof_of_address_url", url)

						default:
							fmt.Println("The string does not contain 'Hello' or 'World'")
						}

						fmt.Println(url)
						next.ServeHTTP(w, r)
					}
				}
			}
		})
	}
}

// func UploadPicture(r *http.Request, cld mediabase.Interface, serviceLogger log.ServiceLogger, formName, uid string) (string, error) {
// 	// Get handler for filename, size and headers
// 	file, handler, err := r.FormFile(formName)
// 	if err != nil {
// 		return "", err
// 	}

// 	if handler.Header["Content-Type"][0] == "image/jpeg" || handler.Header["Content-Type"][0] == "image/jpg" {
// 		serviceLogger.Log.Infof("Uploaded File: %+v\n", handler.Filename)
// 		serviceLogger.Log.Infof("File Size: %+v\n", handler.Size/1000/1000)
// 		serviceLogger.Log.Infof("MIME Header: %+v\n", handler.Header)

// 		// extract the file extension from the filename. e.g. "test.jpg" -> "jpg" (make sure to check for the case where the file has multiple extension)
// 		fExt := "." + strings.Split(handler.Filename, ".")[len(strings.Split(handler.Filename, "."))-1]
// 		fName := uid + "_" + formName + fExt

// 		createdFile, err := os.Create(fName)
// 		if err != nil {
// 			return "", err
// 		}

// 		defer func() {
// 			file.Close()
// 			createdFile.Close()
// 			os.Remove(fName)
// 		}()

// 		// Copy the uploaded file to the created file on the filesystem
// 		if _, err := io.Copy(createdFile, file); err != nil {
// 			return "", err
// 		}

// 		url, err := cld.UploadAsset("Profile Picture", uid, fName)
// 		if err != nil {
// 			return "", err
// 		}

// 		return url, err
// 	}
// 	return "", errors.New("INVALID FILE TYPE")
// }

// func UploadVideo(r *http.Request, cld mediabase.Interface, serviceLogger log.ServiceLogger, formName, uid string) (string, error) {
// 	// Get handler for filename, size and headers
// 	file, handler, err := r.FormFile(formName)
// 	if err != nil {
// 		return "", err
// 	}

// 	if handler.Header["Content-Type"][0] == "video/mp4" {
// 		serviceLogger.Log.Infof("Uploaded File: %+v\n", handler.Filename)
// 		serviceLogger.Log.Infof("File Size: %+v\n", handler.Size/1000/1000)
// 		serviceLogger.Log.Infof("MIME Header: %+v\n", handler.Header)

// 		// extract the file extension from the filename. e.g. "test.mp4" -> ".mp4" (make sure to check for the case where the file has multiple extension)
// 		vExt := "." + strings.Split(handler.Filename, ".")[len(strings.Split(handler.Filename, "."))-1]
// 		vName := uid + "_" + formName + vExt

// 		createdFile, err := os.Create(vName)
// 		if err != nil {
// 			return "", err
// 		}

// 		defer func() {
// 			file.Close()
// 			createdFile.Close()
// 			os.Remove(vName)
// 		}()

// 		// Copy the uploaded file to the created file on the filesystem
// 		if _, err := io.Copy(createdFile, file); err != nil {
// 			return "", err
// 		}

// 		url, err := cld.UploadAsset("Profile Video", uid, vName)
// 		if err != nil {
// 			return "", err
// 		}

// 		return url, err
// 	}
// 	return "", errors.New("INVALID FILE TYPE")
// }
