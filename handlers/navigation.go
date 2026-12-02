package handlers

import (
	"fmt"

	"github.com/AndreHeber/go-sqlite-blog/models"
)

// loadTagGroups 按标签分组加载已发布文章，用于首页左侧的分类目录。
// 每个标签下最多展示 30 篇，按置顶优先、发布时间倒序排列。
func loadTagGroups(env *models.Env) ([]models.Tag, error) {
	rows, err := env.DB.QueryContext(env.Ctx, `
		SELECT t.id, t.name, t.slug, a.id, a.title
		FROM tags t
		JOIN article_tags at ON at.tag_id = t.id
		JOIN articles a ON a.id = at.article_id
		WHERE a.approved = 1
		ORDER BY t.name COLLATE NOCASE, a.pinned DESC, a.created_at DESC, a.id DESC`)
	if err != nil {
		return nil, fmt.Errorf("loadTagGroups: %w", err)
	}
	defer rows.Close()

	groups := make([]models.Tag, 0)
	indexByID := make(map[int64]int)
	for rows.Next() {
		var (
			group models.Tag
			article models.Article
		)
		if err := rows.Scan(&group.ID, &group.Name, &group.Slug, &article.ID, &article.Title); err != nil {
			return nil, fmt.Errorf("loadTagGroups: %w", err)
		}

		index, exists := indexByID[group.ID]
		if !exists {
			group.ArticleCount = 0
			group.Articles = make([]models.Article, 0, 30)
			groups = append(groups, group)
			index = len(groups) - 1
			indexByID[group.ID] = index
		}

		if len(groups[index].Articles) < 30 {
			groups[index].Articles = append(groups[index].Articles, article)
		}
		groups[index].ArticleCount++
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("loadTagGroups: %w", err)
	}
	return groups, nil
}

func loadNavigation(env *models.Env) ([]models.Tag, []models.Page, error) {
	tagRows, err := env.DB.QueryContext(env.Ctx, `
		SELECT DISTINCT t.id, t.name, t.slug
		FROM tags t
		JOIN article_tags at ON at.tag_id = t.id
		JOIN articles a ON a.id = at.article_id AND a.approved = 1
		ORDER BY t.name COLLATE NOCASE`)
	if err != nil {
		return nil, nil, fmt.Errorf("load navigation tags: %w", err)
	}
	tags := make([]models.Tag, 0)
	for tagRows.Next() {
		var tag models.Tag
		if err := tagRows.Scan(&tag.ID, &tag.Name, &tag.Slug); err != nil {
			tagRows.Close()
			return nil, nil, fmt.Errorf("load navigation tags: %w", err)
		}
		tags = append(tags, tag)
	}
	if err := tagRows.Err(); err != nil {
		tagRows.Close()
		return nil, nil, fmt.Errorf("load navigation tags: %w", err)
	}
	if err := tagRows.Close(); err != nil {
		return nil, nil, fmt.Errorf("load navigation tags: %w", err)
	}

	pageRows, err := env.DB.QueryContext(env.Ctx, `
		SELECT title, slug
		FROM pages
		WHERE status = 'published'
		ORDER BY title COLLATE NOCASE`)
	if err != nil {
		return nil, nil, fmt.Errorf("load navigation pages: %w", err)
	}
	pages := make([]models.Page, 0)
	for pageRows.Next() {
		var page models.Page
		if err := pageRows.Scan(&page.Title, &page.Slug); err != nil {
			pageRows.Close()
			return nil, nil, fmt.Errorf("load navigation pages: %w", err)
		}
		pages = append(pages, page)
	}
	if err := pageRows.Err(); err != nil {
		pageRows.Close()
		return nil, nil, fmt.Errorf("load navigation pages: %w", err)
	}
	if err := pageRows.Close(); err != nil {
		return nil, nil, fmt.Errorf("load navigation pages: %w", err)
	}
	return tags, pages, nil
}
