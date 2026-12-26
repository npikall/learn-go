package blog_test

import (
	"bytes"
	"io"
	"os"
	"testing"

	approvals "github.com/approvals/go-approval-tests"
	"github.com/approvals/go-approval-tests/reporters"
	"github.com/npikall/learn-go/blog"
)

func TestMain(m *testing.M) {
	approvals.UseReporter(
		reporters.NewFirstWorkingReporter(
			reporters.NewEnvironmentVariableReporter(),
			reporters.NewSystemoutReporter(),
		),
	)
	approvals.UseFolder("testdata")

	os.Exit(m.Run())
}

func TestRenderer(t *testing.T) {
	aPost := blog.Post{
		Title: "hello world",
		Body: `# First recipe!
Welcome to my **amazing recipe blog**.
I am going to write about my family recipes,
and make sure I write a long,
irrelevant and boring story about my family before you get to the actual instructions.`,
		Desc: "This is a description",
		Tags: []string{"go", "tdd"},
	}

	postRenderer, err := blog.NewPostRenderer()
	requireNoError(t, err)

	t.Run("it converts a single post into HTML", func(t *testing.T) {
		buf := bytes.Buffer{}

		err := postRenderer.Render(&buf, aPost)

		requireNoError(t, err)
		approvals.VerifyString(t, buf.String())
	})

	t.Run("it renders an index of posts", func(t *testing.T) {
		buf := bytes.Buffer{}
		posts := []blog.Post{{Title: "Hello World"}, {Title: "Hello World 2"}}

		err := postRenderer.RenderIndex(&buf, posts)

		requireNoError(t, err)
		approvals.VerifyString(t, buf.String())
	})
}

func BenchmarkRender(b *testing.B) {
	aPost := blog.Post{
		Title: "hello world",
		Body:  "This is a post",
		Desc:  "This is a description",
		Tags:  []string{"go", "tdd"},
	}
	postRenderer, err := blog.NewPostRenderer()
	requireNoError(b, err)

	for b.Loop() {
		postRenderer.Render(io.Discard, aPost)
	}
}
