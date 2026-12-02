package handlers

import (
	"context"
	"log/slog"
	"testing"

	"github.com/AndreHeber/go-sqlite-blog/db"
	"github.com/AndreHeber/go-sqlite-blog/models"
)

func TestLoadTagGroups(t *testing.T) {
	testDB, err := db.ConnectDB("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer testDB.Close()

	if _, err := testDB.Exec(`
		CREATE TABLE tags (id INTEGER PRIMARY KEY, name TEXT NOT NULL, slug TEXT NOT NULL);
		CREATE TABLE articles (id INTEGER PRIMARY KEY, title TEXT, approved BOOLEAN, pinned BOOLEAN NOT NULL DEFAULT 0, created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP);
		CREATE TABLE article_tags (article_id INTEGER, tag_id INTEGER);
		INSERT INTO tags(id,name,slug) VALUES (1,'Solana','solana'),(2,'Go','go'),(3,'空标签','empty');
		INSERT INTO articles(id,title,approved,pinned) VALUES
			(10,'置顶 Solana',1,1),(11,'普通 Solana',1,0),(12,'草稿 Solana',0,0),(13,'Go 文章',1,0);
		INSERT INTO article_tags(article_id,tag_id) VALUES
			(10,1),(11,1),(12,1),(13,2);
	`); err != nil {
		t.Fatal(err)
	}

	env := &models.Env{DB: testDB, Ctx: context.Background(), Logger: slog.Default()}
	groups, err := loadTagGroups(env)
	if err != nil {
		t.Fatal(err)
	}

	if len(groups) != 2 {
		t.Fatalf("tag groups = %d, want 2", len(groups))
	}
	if groups[0].Name != "Go" || groups[1].Name != "Solana" {
		t.Fatalf("groups ordered by name: %#v", groups)
	}
	if groups[1].ArticleCount != 2 {
		t.Fatalf("Solana ArticleCount = %d, want 2", groups[1].ArticleCount)
	}
	if len(groups[1].Articles) != 2 {
		t.Fatalf("Solana articles = %d, want 2", len(groups[1].Articles))
	}
	if groups[1].Articles[0].ID != 10 {
		t.Fatalf("pinned article should come first, got article %d", groups[1].Articles[0].ID)
	}
	for _, group := range groups {
		if group.Name == "空标签" {
			t.Fatal("empty tag must not be included")
		}
	}
}

func TestLoadNavigationIncludesPublishedPagesAndTags(t *testing.T) {
	testDB, err := db.ConnectDB("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer testDB.Close()

	if _, err := testDB.Exec(`
		CREATE TABLE tags (id INTEGER PRIMARY KEY, name TEXT NOT NULL, slug TEXT NOT NULL);
		CREATE TABLE articles (id INTEGER PRIMARY KEY, approved BOOLEAN);
		CREATE TABLE article_tags (article_id INTEGER, tag_id INTEGER);
		CREATE TABLE pages (title TEXT, slug TEXT, status TEXT);
		INSERT INTO tags(id,name,slug) VALUES (1,'Solana','solana'),(2,'Draft Only','draft-only');
		INSERT INTO articles(id,approved) VALUES (1,1),(2,0);
		INSERT INTO article_tags(article_id,tag_id) VALUES (1,1),(2,2);
		INSERT INTO pages(title,slug,status) VALUES ('Published Page','published','published'),('Draft Page','draft','draft');
	`); err != nil {
		t.Fatal(err)
	}

	tags, pages, err := loadNavigation(&models.Env{DB: testDB, Ctx: context.Background(), Logger: slog.Default()})
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 1 || tags[0].Name != "Solana" {
		t.Fatalf("navigation tags = %#v", tags)
	}
	if len(pages) != 1 || pages[0].Slug != "published" {
		t.Fatalf("navigation pages = %#v", pages)
	}
}
