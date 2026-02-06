// Package xhs provides a Go SDK for interacting with Xiaohongshu (Little Red Book).
package xhs

import (
	"context"
	"time"

	"github.com/go-rod/rod"
	"github.com/xpzouying/xiaohongshu-mcp/pkg/types"
)

// Client represents a Xiaohongshu client.
type Client struct {
	browser *rod.Browser
}

// NewClient creates a new Xiaohongshu client.
func NewClient(browser *rod.Browser) *Client {
	return &Client{
		browser: browser,
	}
}

// LoginAction wraps the login functionality.
type LoginAction struct {
	Page *rod.Page
}

// NewLogin creates a new login action.
func NewLogin(page *rod.Page) *LoginAction {
	return &LoginAction{Page: page}
}

// CheckLoginStatus checks the login status.
func (l *LoginAction) CheckLoginStatus(ctx context.Context) (bool, error) {
	login := NewLogin(l.Page)
	return login.CheckLoginStatus(ctx)
}

// FetchQrcodeImage fetches the QR code image for login.
func (l *LoginAction) FetchQrcodeImage(ctx context.Context) (string, bool, error) {
	login := NewLogin(l.Page)
	return login.FetchQrcodeImage(ctx)
}

// WaitForLogin waits for the user to complete the login.
func (l *LoginAction) WaitForLogin(ctx context.Context) bool {
	login := NewLogin(l.Page)
	return login.WaitForLogin(ctx)
}

// PublishImageAction wraps the image publishing functionality.
type PublishImageAction struct {
	Page *rod.Page
}

// NewPublishImageAction creates a new image publishing action.
func NewPublishImageAction(page *rod.Page) (*PublishImageAction, error) {
	action, err := NewPublishImageAction(page)
	if err != nil {
		return nil, err
	}
	return &PublishImageAction{Page: page}, nil
}

// Publish publishes image content.
func (p *PublishImageAction) Publish(ctx context.Context, content PublishImageContent) error {
	action, err := NewPublishImageAction(p.Page)
	if err != nil {
		return err
	}
	return action.Publish(ctx, content)
}

// PublishVideoAction wraps the video publishing functionality.
type PublishVideoAction struct {
	Page *rod.Page
}

// NewPublishVideoAction creates a new video publishing action.
func NewPublishVideoAction(page *rod.Page) (*PublishVideoAction, error) {
	action, err := NewPublishVideoAction(page)
	if err != nil {
		return nil, err
	}
	return &PublishVideoAction{Page: page}, nil
}

// PublishVideo publishes video content.
func (p *PublishVideoAction) PublishVideo(ctx context.Context, content PublishVideoContent) error {
	action, err := NewPublishVideoAction(p.Page)
	if err != nil {
		return err
	}
	return action.PublishVideo(ctx, content)
}

// FeedsListAction wraps the feeds listing functionality.
type FeedsListAction struct {
	Page *rod.Page
}

// NewFeedsListAction creates a new feeds listing action.
func NewFeedsListAction(page *rod.Page) *FeedsListAction {
	return &FeedsListAction{Page: page}
}

// GetFeedsList gets the list of feeds.
func (f *FeedsListAction) GetFeedsList(ctx context.Context) ([]Feed, error) {
	action := NewFeedsListAction(f.Page)
	return action.GetFeedsList(ctx)
}

// SearchAction wraps the search functionality.
type SearchAction struct {
	Page *rod.Page
}

// NewSearchAction creates a new search action.
func NewSearchAction(page *rod.Page) *SearchAction {
	return &SearchAction{Page: page}
}

// Search searches for feeds.
func (s *SearchAction) Search(ctx context.Context, keyword string, filters ...FilterOption) ([]Feed, error) {
	action := NewSearchAction(s.Page)
	return action.Search(ctx, keyword, filters...)
}

// FeedDetailAction wraps the feed detail functionality.
type FeedDetailAction struct {
	Page *rod.Page
}

// NewFeedDetailAction creates a new feed detail action.
func NewFeedDetailAction(page *rod.Page) *FeedDetailAction {
	return &FeedDetailAction{Page: page}
}

// GetFeedDetailWithConfig gets feed detail with custom configuration.
func (f *FeedDetailAction) GetFeedDetailWithConfig(ctx context.Context, feedID, xsecToken string, loadAllComments bool, config CommentLoadConfig) (*FeedDetail, error) {
	action := NewFeedDetailAction(f.Page)
	return action.GetFeedDetailWithConfig(ctx, feedID, xsecToken, loadAllComments, config)
}

// UserProfileAction wraps the user profile functionality.
type UserProfileAction struct {
	Page *rod.Page
}

// NewUserProfileAction creates a new user profile action.
func NewUserProfileAction(page *rod.Page) *UserProfileAction {
	return &UserProfileAction{Page: page}
}

// UserProfile gets user profile information.
func (u *UserProfileAction) UserProfile(ctx context.Context, userID, xsecToken string) (*UserProfileResponse, error) {
	action := NewUserProfileAction(u.Page)
	return action.UserProfile(ctx, userID, xsecToken)
}

// GetMyProfileViaSidebar gets the current user's profile via sidebar.
func (u *UserProfileAction) GetMyProfileViaSidebar(ctx context.Context) (*UserProfileResponse, error) {
	action := NewUserProfileAction(u.Page)
	return action.GetMyProfileViaSidebar(ctx)
}

// CommentFeedAction wraps the comment functionality.
type CommentFeedAction struct {
	Page *rod.Page
}

// NewCommentFeedAction creates a new comment action.
func NewCommentFeedAction(page *rod.Page) *CommentFeedAction {
	return &CommentFeedAction{Page: page}
}

// PostComment posts a comment to a feed.
func (c *CommentFeedAction) PostComment(ctx context.Context, feedID, xsecToken, content string) error {
	action := NewCommentFeedAction(c.Page)
	return action.PostComment(ctx, feedID, xsecToken, content)
}

// ReplyToComment replies to a specific comment.
func (c *CommentFeedAction) ReplyToComment(ctx context.Context, feedID, xsecToken, commentID, userID, content string) error {
	action := NewCommentFeedAction(c.Page)
	return action.ReplyToComment(ctx, feedID, xsecToken, commentID, userID, content)
}

// LikeAction wraps the like functionality.
type LikeAction struct {
	Page *rod.Page
}

// NewLikeAction creates a new like action.
func NewLikeAction(page *rod.Page) *LikeAction {
	return &LikeAction{Page: page}
}

// Like likes a feed.
func (l *LikeAction) Like(ctx context.Context, feedID, xsecToken string) error {
	action := NewLikeAction(l.Page)
	return action.Like(ctx, feedID, xsecToken)
}

// Unlike unlikes a feed.
func (l *LikeAction) Unlike(ctx context.Context, feedID, xsecToken string) error {
	action := NewLikeAction(l.Page)
	return action.Unlike(ctx, feedID, xsecToken)
}

// FavoriteAction wraps the favorite functionality.
type FavoriteAction struct {
	Page *rod.Page
}

// NewFavoriteAction creates a new favorite action.
func NewFavoriteAction(page *rod.Page) *FavoriteAction {
	return &FavoriteAction{Page: page}
}

// Favorite favorites a feed.
func (f *FavoriteAction) Favorite(ctx context.Context, feedID, xsecToken string) error {
	action := NewFavoriteAction(f.Page)
	return action.Favorite(ctx, feedID, xsecToken)
}

// Unfavorite unfavorites a feed.
func (f *FavoriteAction) Unfavorite(ctx context.Context, feedID, xsecToken string) error {
	action := NewFavoriteAction(f.Page)
	return action.Unfavorite(ctx, feedID, xsecToken)
}

// PublishImageContent represents content for image publishing.
type PublishImageContent struct {
	Title        string
	Content      string
	Tags         []string
	ImagePaths   []string
	ScheduleTime *time.Time
}

// PublishVideoContent represents content for video publishing.
type PublishVideoContent struct {
	Title        string
	Content      string
	Tags         []string
	VideoPath    string
	ScheduleTime *time.Time
}

// CommentLoadConfig represents configuration for loading comments.
type CommentLoadConfig struct {
	ClickMoreReplies    bool
	MaxRepliesThreshold int
	MaxCommentItems     int
	ScrollSpeed         time.Duration
}

// DefaultCommentLoadConfig returns the default comment loading configuration.
func DefaultCommentLoadConfig() CommentLoadConfig {
	return CommentLoadConfig{
		ClickMoreReplies:    true,
		MaxRepliesThreshold: 10,
		MaxCommentItems:     20,
		ScrollSpeed:         time.Millisecond * 100,
	}
}

// Feed represents a feed item.
type Feed struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Images      []string `json:"images"`
	Video       *Video `json:"video,omitempty"`
	Tags        []string `json:"tags"`
	Author      Author `json:"author"`
	Stats       Stats  `json:"stats"`
	CreatedAt   time.Time `json:"created_at"`
}

// Video represents a video item.
type Video struct {
	URL     string `json:"url"`
	Cover   string `json:"cover"`
	Duration int    `json:"duration"` // in seconds
}

// Author represents an author.
type Author struct {
	ID       string `json:"id"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

// Stats represents statistics for a feed.
type Stats struct {
	Likes     int `json:"likes"`
	Comments  int `json:"comments"`
	Saves     int `json:"saves"`
	Shares    int `json:"shares"`
	Views     int `json:"views"`
}

// FilterOption represents a search filter option.
type FilterOption struct {
	Key   string
	Value string
}

// FeedDetail represents detailed information about a feed.
type FeedDetail struct {
	Feed        Feed        `json:"feed"`
	Description string      `json:"description"`
	Comments    []Comment   `json:"comments"`
	Tags        []string    `json:"tags"`
	Location    *Location   `json:"location,omitempty"`
	RelatedFeeds []Feed     `json:"related_feeds,omitempty"`
}

// Comment represents a comment.
type Comment struct {
	ID        string    `json:"id"`
	Content   string    `json:"content"`
	Author    Author    `json:"author"`
	CreatedAt time.Time `json:"created_at"`
	Replies   []Comment `json:"replies"`
	Likes     int       `json:"likes"`
}

// Location represents a location.
type Location struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Lat  float64 `json:"lat"`
	Lng  float64 `json:"lng"`
}

// UserProfileResponse represents a user profile response.
type UserProfileResponse struct {
	UserBasicInfo UserBasicInfo      `json:"userBasicInfo"`
	Interactions  []UserInteractions `json:"interactions"`
	Feeds         []Feed             `json:"feeds"`
}

// UserBasicInfo represents basic user information.
type UserBasicInfo struct {
	ID          string `json:"id"`
	Nickname    string `json:"nickname"`
	Avatar      string `json:"avatar"`
	Description string `json:"description"`
	Gender      string `json:"gender"`
	Followers   int    `json:"followers"`
	Following   int    `json:"following"`
	Posts       int    `json:"posts"`
}

// UserInteractions represents user interactions.
type UserInteractions struct {
	Type  string `json:"type"` // like, comment, save, etc.
	Count int    `json:"count"`
}