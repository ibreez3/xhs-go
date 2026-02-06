# xhs-go

xhs-go is a Go SDK for interacting with Xiaohongshu (Little Red Book). It provides a simple interface to perform common operations such as publishing content, searching feeds, managing user profiles, and interacting with posts.

## Features

- **Login Management**: QR code login, login status checking
- **Content Publishing**: Image and video publishing with scheduling support
- **Feed Operations**: Listing, searching, and retrieving feed details
- **User Management**: Profile retrieval and management
- **Interactions**: Commenting, liking, and favoriting posts
- **Browser Automation**: Built on top of go-rod for reliable browser automation

## Installation

```bash
go get github.com/ibreez3/xhs-go
```

## Usage

### Basic Example

```go
package main

import (
    "context"
    "log"
    
    "github.com/go-rod/rod"
    "github.com/ibreez3/xhs-go/xhs"
)

func main() {
    // Initialize browser
    browser := rod.New().MustConnect()
    defer browser.MustClose()

    // Create client
    client := xhs.New(browser)

    // Check login status
    isLoggedIn, err := client.CheckLoginStatus(context.Background())
    if err != nil {
        log.Fatal(err)
    }

    if !isLoggedIn {
        log.Println("Not logged in, please scan QR code to login")
        // Handle login process
    } else {
        log.Println("Already logged in")
    }

    // Use the client for various operations
    // ...
}
```

### Publishing Content

```go
// Publish an image post
content := xiaohongshu.PublishImageContent{
    Title:   "My Post Title",
    Content: "This is my post content",
    Tags:    []string{"tag1", "tag2"},
    ImagePaths: []string{"/path/to/image1.jpg", "/path/to/image2.jpg"},
}

err := client.PublishImage(context.Background(), content)
if err != nil {
    log.Fatal(err)
}
```

### Searching Feeds

```go
feeds, err := client.SearchFeeds(context.Background(), "美食", xiaohongshu.FilterOption{
    Key:   "sort",
    Value: "popular",
})
if err != nil {
    log.Fatal(err)
}

for _, feed := range feeds {
    log.Printf("Found feed: %s", feed.Title)
}
```

## API Reference

### Client Methods

#### Login Methods
- `CheckLoginStatus(ctx) (bool, error)` - Check if currently logged in
- `GetLoginQrcode(ctx) (string, bool, error)` - Get QR code for login
- `WaitForLogin(ctx) bool` - Wait for user to complete login

#### Publishing Methods
- `PublishImage(ctx, content) error` - Publish an image post
- `PublishVideo(ctx, content) error` - Publish a video post

#### Feed Methods
- `GetFeedsList(ctx) ([]Feed, error)` - Get list of feeds
- `SearchFeeds(ctx, keyword, filters...) ([]Feed, error)` - Search for feeds
- `GetFeedDetail(ctx, feedID, xsecToken, loadAllComments, config) (*FeedDetail, error)` - Get detailed feed information

#### User Methods
- `GetUserProfile(ctx, userID, xsecToken) (*UserProfileResponse, error)` - Get user profile
- `GetMyProfile(ctx) (*UserProfileResponse, error)` - Get current user profile

#### Interaction Methods
- `PostComment(ctx, feedID, xsecToken, content) error` - Post a comment
- `ReplyToComment(ctx, feedID, xsecToken, commentID, userID, content) error` - Reply to a comment
- `LikeFeed(ctx, feedID, xsecToken) error` - Like a feed
- `UnlikeFeed(ctx, feedID, xsecToken) error` - Unlike a feed
- `FavoriteFeed(ctx, feedID, xsecToken) error` - Favorite a feed
- `UnfavoriteFeed(ctx, feedID, xsecToken) error` - Unfavorite a feed

## Contributing

We welcome contributions! Please see our [Contributing Guide](CONTRIBUTING.md) for more details.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.