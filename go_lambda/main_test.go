package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

const chrome = "Mozilla/5.0 (Windows NT 10.0) AppleWebKit/537.36 Chrome/140.0 Safari/537.36"

type fakeDB struct {
	added  int
	visits []Visit
	putErr error
}

func views(n string) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{"views": &types.AttributeValueMemberN{Value: n}}
}

func (f *fakeDB) GetItem(context.Context, *dynamodb.GetItemInput, ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error) {
	return &dynamodb.GetItemOutput{Item: views("41")}, nil
}

func (f *fakeDB) UpdateItem(context.Context, *dynamodb.UpdateItemInput, ...func(*dynamodb.Options)) (*dynamodb.UpdateItemOutput, error) {
	f.added++
	return &dynamodb.UpdateItemOutput{Attributes: views("42")}, nil
}

func (f *fakeDB) PutItem(_ context.Context, in *dynamodb.PutItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error) {
	if f.putErr != nil {
		return nil, f.putErr
	}
	var v Visit
	if err := attributevalue.UnmarshalMap(in.Item, &v); err != nil {
		return nil, err
	}
	f.visits = append(f.visits, v)
	return &dynamodb.PutItemOutput{}, nil
}

func request(userAgent string) events.LambdaFunctionURLRequest {
	return events.LambdaFunctionURLRequest{
		Headers: map[string]string{
			"user-agent":                            userAgent,
			"cloudfront-viewer-country":             "BR",
			"cloudfront-viewer-country-name":        "Brazil",
			"cloudfront-viewer-country-region-name": "S%C3%A3o Paulo",
			"cloudfront-viewer-city":                "S%C3%A3o Paulo",
			"cloudfront-viewer-isp":                 "Example Telecom",
			"cloudfront-is-mobile-viewer":           "true",
		},
		QueryStringParameters: map[string]string{
			"ref":  "resume",
			"from": "https://www.linkedin.com/in/someone?secret=1",
		},
		RequestContext: events.LambdaFunctionURLRequestContext{RequestID: "abc"},
	}
}

func run(t *testing.T, db *fakeDB, req events.LambdaFunctionURLRequest) int {
	t.Helper()
	now := func() time.Time { return time.Date(2027, 1, 2, 3, 4, 5, 0, time.UTC) }
	got, err := counter{db: db, now: now}.handle(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestRecordsVisit(t *testing.T) {
	db := &fakeDB{}
	if got := run(t, db, request(chrome)); got != 42 || db.added != 1 {
		t.Fatalf("views = %d, added = %d", got, db.added)
	}
	want := Visit{
		Month: "2027-01", VisitID: "2027-01-02T03:04:05.000Z#abc",
		Country: "Brazil", Region: "São Paulo", City: "São Paulo", Network: "Example Telecom",
		Device: "phone", Browser: "Chrome", Referrer: "linkedin.com", Tag: "resume",
		ExpiresAt: time.Date(2028, 1, 2, 3, 4, 5, 0, time.UTC).Unix(),
	}
	if len(db.visits) != 1 || db.visits[0] != want {
		t.Fatalf("visits = %+v\nwant %+v", db.visits, want)
	}
}

func TestBotIsNotCounted(t *testing.T) {
	db := &fakeDB{}
	if got := run(t, db, request("Googlebot/2.1")); got != 41 || db.added != 0 || len(db.visits) != 0 {
		t.Fatalf("views = %d, added = %d, visits = %d", got, db.added, len(db.visits))
	}
}

func TestDirectCallIsCountedButNotRecorded(t *testing.T) {
	db := &fakeDB{}
	req := events.LambdaFunctionURLRequest{Headers: map[string]string{"user-agent": chrome}}
	if got := run(t, db, req); got != 42 || len(db.visits) != 0 {
		t.Fatalf("views = %d, visits = %d", got, len(db.visits))
	}
}

func TestCountSurvivesFailedRecord(t *testing.T) {
	if got := run(t, &fakeDB{putErr: errors.New("denied")}, request(chrome)); got != 42 {
		t.Fatalf("views = %d", got)
	}
}
