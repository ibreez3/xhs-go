// Package xhs provides a Go SDK for interacting with Xiaohongshu (Little Red Book).
package xhs

import (
	"context"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	"github.com/xpzouying/xiaohongshu-mcp/pkg/xiaohongshu"
)

// XhsClient is the main client for interacting with Xiaohongshu.
type XhsClient struct {
	browser *rod.Browser
}

// New creates a new Xiaohongshu client.
func New(browser *rod.Browser) *XhsClient {
	return &XhsClient{
		browser: browser,
	}
}

// Login methods
func (c *XhsClient) CheckLoginStatus(ctx context.Context) (bool, error) {
	page := c.browser.Page(proto.MustParse("about:blank"))
	defer page.Close()
	login := xiaohongshu.NewLogin(page)
	return login.CheckLoginStatus(ctx)
}

func (c *XhsClient) GetLoginQrcode(ctx context.Context) (string, bool, error) {
	page := c.browser.Page(proto.MustParse("about:blank"))
	defer page.Close()
	login := xiaohongshu.NewLogin(page)
	return login.FetchQrcodeImage(ctx)
}

func (c *XhsClient) WaitForLogin(ctx context.Context) bool {
	page := c.browser.Page(proto.MustParse("about:blank"))
	defer page.Close()
	login := xiaohongshu.NewLogin(page)
	return login.WaitForLogin(ctx)
}

// Publishing methods
func (c *XhsClient) PublishImage(ctx context.Context, content xiaohongshu.PublishImageContent) error {
	page := c.browser.Page(proto.MustParse("about:blank"))
	defer page.Close()
	action, err := xiaohongshu.NewPublishImageAction(page)
	if err != nil {
		return err
	}
	return action.Publish(ctx, content)
}

func (c *XhsClient) PublishVideo(ctx context.Context, content xiaohongshu.PublishVideoContent) error {
	page := c.browser.Page(proto.MustParse("about:blank"))
	defer page.Close()
	action, err := xiaohongshu.NewPublishVideoAction(page)
	if err != nil {
		return err
	}
	return action.PublishVideo(ctx, content)
}

// Feed methods
func (c *XhsClient) GetFeedsList(ctx context.Context) ([]xiaohongshu.Feed, error) {
	page := c.browser.Page(proto.MustParse("about:blank"))
	defer page.Close()
	action := xiaohongshu.NewFeedsListAction(page)
	return action.GetFeedsList(ctx)
}

func (c *XhsClient) SearchFeeds(ctx context.Context, keyword string, filters ...xiaohongshu.FilterOption) ([]xiaohongshu.Feed, error) {
	page := c.browser.Page(proto.MustParse("about:blank"))
	defer page.Close()
	action := xiaohongshu.NewSearchAction(page)
	return action.Search(ctx, keyword, filters...)
}

func (c *XhsClient) GetFeedDetail(ctx context.Context, feedID, xsecToken string, loadAllComments bool, config xiaohongshu.CommentLoadConfig) (*xiaohongshu.FeedDetail, error) {
	page := c.browser.Page(proto.MustParse("about:blank"))
	defer page.Close()
	action := xiaohongshu.NewFeedDetailAction(page)
	return action.GetFeedDetailWithConfig(ctx, feedID, xsecToken, loadAllComments, config)
}

// User methods
func (c *XhsClient) GetUserProfile(ctx context.Context, userID, xsecToken string) (*xiaohongshu.UserProfileResponse, error) {
	page := c.browser.Page(proto.MustParse("about:blank"))
	defer page.Close()
	action := xiaohongshu.NewUserProfileAction(page)
	return action.UserProfile(ctx, userID, xsecToken)
}

func (c *XhsClient) GetMyProfile(ctx context.Context) (*xiaohongshu.UserProfileResponse, error) {
	page := c.browser.Page(proto.MustParse("about:blank"))
	defer page.Close()
	action := xiaohongshu.NewUserProfileAction(page)
	return action.GetMyProfileViaSidebar(ctx)
}

// Interaction methods
func (c *XhsClient) PostComment(ctx context.Context, feedID, xsecToken, content string) error {
	page := c.browser.Page(proto.MustParse("about:blank"))
	defer page.Close()
	action := xiaohongshu.NewCommentFeedAction(page)
	return action.PostComment(ctx, feedID, xsecToken, content)
}

func (c *XhsClient) ReplyToComment(ctx context.Context, feedID, xsecToken, commentID, userID, content string) error {
	page := c.browser.Page(proto.MustParse("about:blank"))
	defer page.Close()
	action := xiaohongshu.NewCommentFeedAction(page)
	return action.ReplyToComment(ctx, feedID, xsecToken, commentID, userID, content)
}

func (c *XhsClient) LikeFeed(ctx context.Context, feedID, xsecToken string) error {
	page := c.browser.Page(proto.MustParse("about:blank"))
	defer page.Close()
	action := xiaohongshu.NewLikeAction(page)
	return action.Like(ctx, feedID, xsecToken)
}

func (c *XhsClient) UnlikeFeed(ctx context.Context, feedID, xsecToken string) error {
	page := c.browser.Page(proto.MustParse("about:blank"))
	defer page.Close()
	action := xiaohongshu.NewLikeAction(page)
	return action.Unlike(ctx, feedID, xsecToken)
}

func (c *XhsClient) FavoriteFeed(ctx context.Context, feedID, xsecToken string) error {
	page := c.browser.Page(proto.MustParse("about:blank"))
	defer page.Close()
	action := xiaohongshu.NewFavoriteAction(page)
	return action.Favorite(ctx, feedID, xsecToken)
}

func (c *XhsClient) UnfavoriteFeed(ctx context.Context, feedID, xsecToken string) error {
	page := c.browser.Page(proto.MustParse("about:blank"))
	defer page.Close()
	action := xiaohongshu.NewFavoriteAction(page)
	return action.Unfavorite(ctx, feedID, xsecToken)
}