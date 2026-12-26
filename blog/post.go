package blog

import (
	"bufio"
	"fmt"
	"io"
	"io/fs"
	"strings"
)

const (
	titleSeparator = "Title: "
	descSeparator  = "Description: "
	tagsSeparator  = "Tags: "
)

type Post struct {
	Title, Desc, Body string
	Tags              []string
}

func (p Post) SanitisedTitle() string {
	return strings.ToLower(strings.ReplaceAll(p.Title, " ", "-"))
}

func NewPostsFromFS(fsys fs.FS) ([]Post, error) {
	dir, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}

	var posts []Post
	for _, f := range dir {
		post, err := getPost(fsys, f.Name())
		if err != nil {
			// TODO: needs clarification, should we totally fail if one file fails? or just ignore?
			return nil, err
		}
		posts = append(posts, post)
	}
	return posts, nil
}

func getPost(fsys fs.FS, fileName string) (Post, error) {
	postFile, err := fsys.Open(fileName)
	if err != nil {
		return Post{}, err
	}
	defer postFile.Close()
	return newPost(postFile)
}

func newPost(postFile io.Reader) (Post, error) {
	scanner := bufio.NewScanner(postFile)

	readMetaLine := func(tagName string) string {
		scanner.Scan()
		return strings.TrimPrefix(scanner.Text(), tagName)
	}

	return Post{
		Title: readMetaLine(titleSeparator),
		Desc:  readMetaLine(descSeparator),
		Tags:  strings.Split(readMetaLine(tagsSeparator), ", "),
		Body:  readBody(scanner),
	}, nil
}

func readBody(scanner *bufio.Scanner) string {
	scanner.Scan() // skip line

	var sb strings.Builder
	for scanner.Scan() {
		fmt.Fprintln(&sb, scanner.Text())
	}
	return strings.TrimSuffix(sb.String(), "\n")
}
