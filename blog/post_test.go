package blog_test

import (
	"errors"
	"io/fs"
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/npikall/learn-go/blog"
)

type StubFailingFS struct{}

func (s StubFailingFS) Open(name string) (fs.File, error) {
	return nil, errors.New("oh no, i always fail")
}

func TestNewBlogPost(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		const (
			firstBody = `Title: Post 1
Description: Description 1
Tags: tdd, go
---
Hello
World`
			secondBody = `Title: Post 2
Description: Description 2
Tags: tdd, go
---
Foo
Bar`
		)
		fs := fstest.MapFS{
			"hello-world.md":  {Data: []byte(firstBody)},
			"hello-world2.md": {Data: []byte(secondBody)},
		}

		posts, err := blog.NewPostsFromFS(fs)
		requireNoError(t, err)
		assertEquals(t, len(posts), len(fs))

		assertEquals(t, posts[0], blog.Post{
			Title: "Post 1",
			Desc:  "Description 1",
			Tags:  []string{"tdd", "go"},
			Body: `Hello
World`,
		})
	})

	t.Run("errors", func(t *testing.T) {
		_, err := blog.NewPostsFromFS(StubFailingFS{})
		requireError(t, err)
	})
}

func assertEquals[V any](t testing.TB, got, want V) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got=%+v, want=%+v", got, want)
	}
}

func requireNoError(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal("unexpected error:", err)
	}
}

func requireError(t testing.TB, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("got=nil, but expected an error", err)
	}
}
