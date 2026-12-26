package port

import "context"

// AnyVersion is the version to save a document with, whatever is there.
const AnyVersion = "*"

// Workspaces is the incoming port for what the web app keeps for a person: the
// drawing, its images, the library, chats and settings. Whoever knows the id of
// a workspace can use it. All documents are JSON.
type Workspaces interface {
	// Create returns the id of a new workspace.
	Create() string
	// Valid reports whether it may be the id of a workspace.
	Valid(id string) bool
	// Document returns a document and its version.
	Document(ctx context.Context, workspace, name string) (data []byte, version string, err error)
	// Save replaces a document if it still has the version, or if there is none
	// and the version is empty. It returns the new version.
	Save(ctx context.Context, workspace, name, version string, data []byte) (string, error)
	// Set changes the settings in changes, an object, and keeps the others.
	Set(ctx context.Context, workspace string, changes []byte) error
	// Image returns an image of the drawing.
	Image(ctx context.Context, workspace, id string) ([]byte, error)
	SaveImage(ctx context.Context, workspace, id string, data []byte) error
}
