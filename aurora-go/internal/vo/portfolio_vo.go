package vo

// PortfolioVO 后台编辑作品集（人工配置项，同步时不触碰这些字段）
type PortfolioVO struct {
	ID         uint    `json:"id" binding:"required"`
	Cover      string  `json:"cover,omitempty" binding:"omitempty,max=500"`
	Homepage   *string `json:"homepage,omitempty" binding:"omitempty,max=500"`
	Sort       int     `json:"sort,omitempty"`
	IsFeatured *int8   `json:"isFeatured,omitempty" binding:"omitempty,oneof=0 1"`
	IsVisible  *int8   `json:"isVisible,omitempty" binding:"omitempty,oneof=0 1"`
}

// PortfolioCreateVO 后台新建作品集
type PortfolioCreateVO struct {
	Name        string `json:"name" binding:"required,max=128"`
	Description string `json:"description,omitempty" binding:"omitempty,max=500"`
	HtmlURL     string `json:"htmlUrl" binding:"required,max=500"`
	Homepage    string `json:"homepage,omitempty" binding:"omitempty,max=500"`
	Cover       string `json:"cover,omitempty" binding:"omitempty,max=500"`
	Language    string `json:"language,omitempty" binding:"omitempty,max=64"`
	Sort        int    `json:"sort,omitempty"`
	IsFeatured  *int8  `json:"isFeatured,omitempty" binding:"omitempty,oneof=0 1"`
	IsVisible   *int8  `json:"isVisible,omitempty" binding:"omitempty,oneof=0 1"`
}
