// View counter for ephraimkwon.com.
//
// CloudFront forwards /api/views here and adds headers describing where the
// visitor is. Each call adds one to the public total and saves one private
// visit record. IP addresses are never stored.
package main

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

const (
	region      = "us-east-2"
	totalTable  = "cloudresume-table"
	totalID     = "1"
	visitsTable = "cloudresume-visits" // created by infra/visits.yml
	keepMonths  = 12
)

// Visit is one private record. DynamoDB deletes it some time after ExpiresAt.
type Visit struct {
	Month     string `dynamodbav:"month"`   // partition key, such as 2027-01
	VisitID   string `dynamodbav:"visitId"` // sort key: UTC time plus request ID
	Country   string `dynamodbav:"country,omitempty"`
	Region    string `dynamodbav:"region,omitempty"`
	City      string `dynamodbav:"city,omitempty"`
	Network   string `dynamodbav:"network,omitempty"` // internet provider or company
	Device    string `dynamodbav:"device"`
	Browser   string `dynamodbav:"browser"`
	Referrer  string `dynamodbav:"referrer,omitempty"` // site name only
	Tag       string `dynamodbav:"tag,omitempty"`      // from ?ref= in the link
	ExpiresAt int64  `dynamodbav:"expiresAt"`
}

// database is the part of the DynamoDB client used here, so tests can fake it.
type database interface {
	GetItem(context.Context, *dynamodb.GetItemInput, ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error)
	UpdateItem(context.Context, *dynamodb.UpdateItemInput, ...func(*dynamodb.Options)) (*dynamodb.UpdateItemOutput, error)
	PutItem(context.Context, *dynamodb.PutItemInput, ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error)
}

type counter struct {
	db  database
	now func() time.Time
}

func main() {
	cfg, err := config.LoadDefaultConfig(context.Background(), config.WithRegion(region))
	if err != nil {
		log.Fatalf("load AWS config: %v", err)
	}
	c := counter{db: dynamodb.NewFromConfig(cfg), now: time.Now}
	lambda.Start(c.handle)
}

func (c counter) handle(ctx context.Context, req events.LambdaFunctionURLRequest) (int, error) {
	if isBot(req.Headers["user-agent"]) {
		return c.total(ctx)
	}

	views, err := c.addView(ctx)
	if err != nil {
		return 0, err
	}

	// Only CloudFront knows the location, so direct calls are counted but not recorded.
	if req.Headers["cloudfront-viewer-country"] != "" {
		// A failed record shouldn't hide the public count.
		if err := c.saveVisit(ctx, newVisit(req, c.now().UTC())); err != nil {
			log.Printf("could not save visit: %v", err)
		}
	}
	return views, nil
}

func totalKey() map[string]types.AttributeValue {
	return map[string]types.AttributeValue{"id": &types.AttributeValueMemberS{Value: totalID}}
}

func (c counter) total(ctx context.Context) (int, error) {
	out, err := c.db.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(totalTable),
		Key:       totalKey(),
	})
	if err != nil {
		return 0, fmt.Errorf("read total: %w", err)
	}
	return readViews(out.Item)
}

// addView adds one in a single step, so simultaneous visits are all counted.
func (c counter) addView(ctx context.Context) (int, error) {
	out, err := c.db.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                aws.String(totalTable),
		Key:                      totalKey(),
		UpdateExpression:         aws.String("ADD #views :one"),
		ExpressionAttributeNames: map[string]string{"#views": "views"},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":one": &types.AttributeValueMemberN{Value: "1"},
		},
		ReturnValues: types.ReturnValueUpdatedNew,
	})
	if err != nil {
		return 0, fmt.Errorf("add view: %w", err)
	}
	return readViews(out.Attributes)
}

func readViews(item map[string]types.AttributeValue) (int, error) {
	n, ok := item["views"].(*types.AttributeValueMemberN)
	if !ok {
		return 0, fmt.Errorf("total has no views number")
	}
	return strconv.Atoi(n.Value)
}

func (c counter) saveVisit(ctx context.Context, v Visit) error {
	item, err := attributevalue.MarshalMap(v)
	if err != nil {
		return err
	}
	_, err = c.db.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(visitsTable),
		Item:      item,
	})
	return err
}

func newVisit(req events.LambdaFunctionURLRequest, now time.Time) Visit {
	h := req.Headers
	country := location(h["cloudfront-viewer-country-name"])
	if country == "" {
		country = h["cloudfront-viewer-country"]
	}
	return Visit{
		Month:     now.Format("2006-01"),
		VisitID:   now.Format("2006-01-02T15:04:05.000Z") + "#" + req.RequestContext.RequestID,
		Country:   country,
		Region:    location(h["cloudfront-viewer-country-region-name"]),
		City:      location(h["cloudfront-viewer-city"]),
		Network:   h["cloudfront-viewer-isp"],
		Device:    device(h),
		Browser:   browser(h["user-agent"]),
		Referrer:  referrerSite(req.QueryStringParameters["from"]),
		Tag:       shorten(req.QueryStringParameters["ref"], 64),
		ExpiresAt: now.AddDate(0, keepMonths, 0).Unix(),
	}
}

// location decodes names such as S%C3%A3o Paulo, which CloudFront percent-encodes.
func location(s string) string {
	if decoded, err := url.PathUnescape(s); err == nil {
		return decoded
	}
	return s
}

// referrerSite keeps the site name and drops the page address, which can be personal.
func referrerSite(s string) string {
	u, err := url.Parse(s)
	if err != nil {
		return ""
	}
	return shorten(strings.TrimPrefix(u.Hostname(), "www."), 100)
}

func shorten(s string, max int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) > max {
		r = r[:max]
	}
	return string(r)
}

func device(h map[string]string) string {
	switch {
	case h["cloudfront-is-tablet-viewer"] == "true":
		return "tablet"
	case h["cloudfront-is-mobile-viewer"] == "true":
		return "phone"
	default:
		return "desktop"
	}
}

func browser(userAgent string) string {
	// Order matters: Edge and Opera also say Chrome, and Chrome also says Safari.
	for _, b := range []struct{ token, name string }{
		{"Edg", "Edge"}, {"OPR/", "Opera"}, {"SamsungBrowser/", "Samsung Internet"},
		{"Firefox/", "Firefox"}, {"FxiOS/", "Firefox"},
		{"Chrome/", "Chrome"}, {"CriOS/", "Chrome"}, {"Safari/", "Safari"},
	} {
		if strings.Contains(userAgent, b.token) {
			return b.name
		}
	}
	return "other"
}

// isBot catches bots that identify themselves. Others can still be counted.
func isBot(userAgent string) bool {
	ua := strings.ToLower(userAgent)
	for _, word := range []string{"bot", "crawler", "spider", "headless", "lighthouse", "preview", "curl/", "python-"} {
		if strings.Contains(ua, word) {
			return true
		}
	}
	return false
}
