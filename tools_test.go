package toolkit

import (
	"fmt"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
)

func TestTools_RandomString(t *testing.T) {
	var testTools Tools

	s := testTools.RandomString(3)

	if len(s) != 3 {
		t.Error("Wrong length random String returned")
	}
}
func TestTools_RandomString_Zero(t *testing.T) {
	var testTools Tools
	s := testTools.RandomString(0)
	if s != "" {
		t.Fatalf("want empty string for n=0, got %q", s)
	}
}

var uploadTests = []struct {
	name          string
	allowedTypes  []string
	renameFile    bool
	errorExpected bool
}{
	{name: "allowed no rename", allowedTypes: []string{"image/jpeg", "image/png"}, renameFile: false, errorExpected: false},
	{name: "allowed rename", allowedTypes: []string{"image/jpeg", "image/png"}, renameFile: true, errorExpected: false},
	{name: "not allowed", allowedTypes: []string{"image/jpeg"}, renameFile: false, errorExpected: true},
}

func TestTools_UploadFiles(t *testing.T) {
	for _, e := range uploadTests {
		//set up a pipe to avoid a buffering
		pipread, pipwrite := io.Pipe()
		writer := multipart.NewWriter(pipwrite)

		waitgroup := sync.WaitGroup{}
		waitgroup.Add(1)

		go func() {
			defer writer.Close()
			defer waitgroup.Done()

			//create the form data filed 'file'
			part, err := writer.CreateFormFile("file", "./testdata/img.png")
			if err != nil {
				t.Error(err)
			}
			f, err := os.Open("./testdata/img.png")
			if err != nil {
				t.Error(err)
			}
			defer f.Close()
			img, _, err := image.Decode(f)
			if err != nil {
				t.Error("error decoading image ", err)
			}
			err = png.Encode(part, img)
			if err != nil {
				t.Error(err)
			}
		}()

		// Read from the pipe which receives the data
		request := httptest.NewRequest("POST", "/", pipread)
		request.Header.Add("Content-Type", writer.FormDataContentType())

		var testTools Tools

		testTools.AllowesFileTypes = e.allowedTypes

		uploadedFiles, err := testTools.UploadFiles(request, "./testdata/uploads/", e.renameFile)
		if err != nil && !e.errorExpected {
			t.Error(err)
		}

		if !e.errorExpected {
			if _, err := os.Stat(fmt.Sprintf("./testdata/uploads/%s", uploadedFiles[0].NewFileName)); os.IsNotExist(err) {
				t.Errorf("%s: expected files to preset :%s", e.name, err.Error())
			}

			//clean up

			_ = os.Remove(fmt.Sprintf("./testdata/uploads/%s", uploadedFiles[0].NewFileName))

		}
		if !e.errorExpected && err != nil {
			t.Errorf("%s: error expectecd but non received", e.name)
		}
		waitgroup.Wait()
	}
}

func TestTools_UploadOneFile(t *testing.T) {

	//set up a pipe to avoid a buffering
	pipread, pipwrite := io.Pipe()
	writer := multipart.NewWriter(pipwrite)

	go func() {
		defer writer.Close()

		//create the form data filed 'file'
		part, err := writer.CreateFormFile("file", "./testdata/img.png")
		if err != nil {
			t.Error(err)
		}
		f, err := os.Open("./testdata/img.png")
		if err != nil {
			t.Error(err)
		}
		defer f.Close()
		img, _, err := image.Decode(f)
		if err != nil {
			t.Error("error decoading image ", err)
		}
		err = png.Encode(part, img)
		if err != nil {
			t.Error(err)
		}
	}()

	// Read from the pipe which receives the data
	request := httptest.NewRequest("POST", "/", pipread)
	request.Header.Add("Content-Type", writer.FormDataContentType())

	var testTools Tools

	//testTools.AllowesFileTypes = e.allowedTypes

	uploadedFiles, err := testTools.UploadOneFile(request, "./testdata/uploads/", true)
	if err != nil {
		t.Error(err)
	}

	if _, err := os.Stat(fmt.Sprintf("./testdata/uploads/%s", uploadedFiles.NewFileName)); os.IsNotExist(err) {
		t.Errorf("expected files to preset :%s", err.Error())
	}

	//clean up

	_ = os.Remove(fmt.Sprintf("./testdata/uploads/%s", uploadedFiles.NewFileName))

}
