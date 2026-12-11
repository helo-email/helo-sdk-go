package helo

import "time"

// ChannelDetailsResponse is a generated schema type.
type ChannelDetailsResponse struct {
	ID              string           `json:"id,omitempty"`
	Name            string           `json:"name,omitempty"`
	DeliveryType    DeliveryType     `json:"deliveryType,omitempty"`
	CreatedAt       time.Time        `json:"createdAt,omitempty"`
	UpdatedAt       time.Time        `json:"updatedAt,omitempty"`
	Tracking        *ChannelTracking `json:"tracking,omitempty"`
	UnsubscribeMode UnsubscribeMode  `json:"unsubscribeMode,omitempty"`
}

// ChannelBasicResponse is a generated schema type.
type ChannelBasicResponse struct {
	ID           string       `json:"id,omitempty"`
	Name         string       `json:"name,omitempty"`
	DeliveryType DeliveryType `json:"deliveryType,omitempty"`
	CreatedAt    time.Time    `json:"createdAt,omitempty"`
}

// ChannelTracking is a generated schema type.
type ChannelTracking struct {
	Links bool `json:"links"`
	Opens bool `json:"opens"`
}

// CreateChannelRequest is a generated schema type.
type CreateChannelRequest struct {
	Name            string                 `json:"name"`
	DeliveryType    DeliveryType           `json:"deliveryType"`
	Tracking        *CreateChannelTracking `json:"tracking,omitempty"`
	UnsubscribeMode UnsubscribeMode        `json:"unsubscribeMode,omitempty"`
}

// CreateChannelTracking is a generated schema type.
type CreateChannelTracking struct {
	Links *bool `json:"links,omitempty"`
	Opens *bool `json:"opens,omitempty"`
}

// ValidationError A single field validation error.
type ValidationError struct {
	Message string `json:"message"`
}

// ErrorResponse Standard error response body.
type ErrorResponse struct {
	Type      string                       `json:"type,omitempty"`
	Title     string                       `json:"title,omitempty"`
	Instance  string                       `json:"instance,omitempty"`
	Status    int                          `json:"status,omitempty"`
	Code      string                       `json:"code,omitempty"`
	Detail    string                       `json:"detail,omitempty"`
	RequestID string                       `json:"requestId,omitempty"`
	Errors    map[string][]ValidationError `json:"errors,omitempty"`
}

// PaginationResultOfChannelBasicResponse is a generated schema type.
type PaginationResultOfChannelBasicResponse struct {
	Results    []ChannelBasicResponse `json:"results"`
	TotalCount int                    `json:"totalCount"`
}

// UpdateChannelRequest is a generated schema type.
type UpdateChannelRequest struct {
	Name            string                 `json:"name,omitempty"`
	DeliveryType    DeliveryType           `json:"deliveryType,omitempty"`
	Tracking        *UpdateChannelTracking `json:"tracking,omitempty"`
	UnsubscribeMode UnsubscribeMode        `json:"unsubscribeMode,omitempty"`
}

// UpdateChannelTracking is a generated schema type.
type UpdateChannelTracking struct {
	Links *bool `json:"links,omitempty"`
	Opens *bool `json:"opens,omitempty"`
}

// ActivityMailAddress is a generated schema type.
type ActivityMailAddress struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

// ActivityEvent is a generated schema type.
type ActivityEvent struct {
	EventID    string            `json:"eventId"`
	MessageID  string            `json:"messageId"`
	ChannelID  string            `json:"channelId"`
	MailType   string            `json:"mailType"`
	MailSource string            `json:"mailSource,omitempty"`
	EventType  EventType         `json:"eventType"`
	Timestamp  time.Time         `json:"timestamp"`
	Subject    string            `json:"subject"`
	Recipients []string          `json:"recipients"`
	Tags       []string          `json:"tags,omitempty"`
	Metadata   map[string]string `json:"metadata,omitempty"`
	Details    map[string]any    `json:"details,omitempty"`
}

// PaginatedEventsResponse is a generated schema type.
type PaginatedEventsResponse struct {
	Cursor     string          `json:"cursor,omitempty"`
	After      int64           `json:"after,omitempty"`
	TotalCount float64         `json:"totalCount"`
	Results    []ActivityEvent `json:"results"`
}

// PaginatedMessagesResponse is a generated schema type.
type PaginatedMessagesResponse struct {
	Cursor     string    `json:"cursor,omitempty"`
	After      int64     `json:"after,omitempty"`
	TotalCount float64   `json:"totalCount"`
	Results    []Message `json:"results"`
}

// Message is a generated schema type.
type Message struct {
	MessageID    string            `json:"messageId"`
	ChannelID    string            `json:"channelId"`
	Timestamp    time.Time         `json:"timestamp"`
	MailType     string            `json:"mailType"`
	MailSource   string            `json:"mailSource"`
	DeliveryType string            `json:"deliveryType"`
	Status       MessageStatus     `json:"status"`
	Subject      string            `json:"subject"`
	Recipients   []string          `json:"recipients"`
	Tags         []string          `json:"tags,omitempty"`
	Statistics   MessageStatistics `json:"statistics"`
}

// MessageStatistics is a generated schema type.
type MessageStatistics struct {
	Delivered    int `json:"delivered"`
	Bounced      int `json:"bounced"`
	Opened       int `json:"opened"`
	Clicked      int `json:"clicked"`
	Complained   int `json:"complained"`
	Unsubscribed int `json:"unsubscribed"`
}

// MessageDetailsResponse is a generated schema type.
type MessageDetailsResponse struct {
	MessageID    string                             `json:"messageId"`
	ChannelID    string                             `json:"channelId"`
	Timestamp    time.Time                          `json:"timestamp"`
	MailType     string                             `json:"mailType"`
	MailSource   string                             `json:"mailSource"`
	DeliveryType string                             `json:"deliveryType"`
	Status       MessageStatus                      `json:"status"`
	Subject      string                             `json:"subject"`
	From         ActivityMailAddress                `json:"from"`
	To           []ActivityMailAddress              `json:"to"`
	Cc           []ActivityMailAddress              `json:"cc,omitempty"`
	Bcc          []ActivityMailAddress              `json:"bcc,omitempty"`
	ReplyTo      []ActivityMailAddress              `json:"replyTo,omitempty"`
	Text         string                             `json:"text,omitempty"`
	Html         string                             `json:"html,omitempty"`
	Body         string                             `json:"body,omitempty"`
	Tags         []string                           `json:"tags,omitempty"`
	Headers      map[string]string                  `json:"headers,omitempty"`
	Metadata     map[string]string                  `json:"metadata,omitempty"`
	Attachments  []MessageDetailsResponseAttachment `json:"attachments,omitempty"`
	Tracking     MessageDetailsResponseTracking     `json:"tracking"`
	Events       []MessageDetailsResponseEvent      `json:"events"`
	Statistics   *MessageStatistics                 `json:"statistics,omitempty"`
}

// CreateDomainRequest is a generated schema type.
type CreateDomainRequest struct {
	Name                 string   `json:"name"`
	ChannelIds           []string `json:"channelIds,omitempty"`
	EnableCustomTracking *bool    `json:"enableCustomTracking,omitempty"`
}

// DnsRecordResponse is a generated schema type.
type DnsRecordResponse struct {
	Type          DnsRecordType   `json:"type,omitempty"`
	Host          string          `json:"host,omitempty"`
	Value         string          `json:"value,omitempty"`
	Status        DnsRecordStatus `json:"status,omitempty"`
	LastCheckedAt time.Time       `json:"lastCheckedAt,omitempty"`
}

// DnsRecordsResponse is a generated schema type.
type DnsRecordsResponse struct {
	DomainKeyActive  *DnsRecordResponse  `json:"domainKeyActive,omitempty"`
	DomainKeyPending *DnsRecordResponse  `json:"domainKeyPending,omitempty"`
	ReturnPath       []DnsRecordResponse `json:"returnPath,omitempty"`
	Tracking         *DnsRecordResponse  `json:"tracking,omitempty"`
}

// DomainChannelResponse is a generated schema type.
type DomainChannelResponse struct {
	ID           string       `json:"id"`
	Name         string       `json:"name"`
	DeliveryType DeliveryType `json:"deliveryType"`
	Deleted      bool         `json:"deleted,omitempty"`
}

// DomainResponse is a generated schema type.
type DomainResponse struct {
	ID        string                  `json:"id"`
	CreatedAt time.Time               `json:"createdAt"`
	Name      string                  `json:"name"`
	Verified  bool                    `json:"verified"`
	Channels  []DomainChannelResponse `json:"channels,omitempty"`
}

// DomainWithDnsResponse is a generated schema type.
type DomainWithDnsResponse struct {
	ID         string                  `json:"id"`
	CreatedAt  time.Time               `json:"createdAt"`
	Name       string                  `json:"name"`
	Verified   bool                    `json:"verified"`
	Channels   []DomainChannelResponse `json:"channels,omitempty"`
	DnsRecords DnsRecordsResponse      `json:"dnsRecords"`
}

// PaginatedResponseOfDomainResponse is a generated schema type.
type PaginatedResponseOfDomainResponse struct {
	TotalCount int              `json:"totalCount"`
	Results    []DomainResponse `json:"results"`
}

// UpdateDomainRequest is a generated schema type.
type UpdateDomainRequest struct {
	ChannelIds           []string `json:"channelIds,omitempty"`
	EnableCustomTracking *bool    `json:"enableCustomTracking,omitempty"`
}

// MailAddress is a generated schema type.
type MailAddress struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

// Attachment is a generated schema type.
type Attachment struct {
	Content     string                `json:"content"`
	ContentID   string                `json:"contentId,omitempty"`
	ContentType string                `json:"contentType,omitempty"`
	FileName    string                `json:"fileName"`
	Disposition AttachmentDisposition `json:"disposition"`
}

// SendBroadcastRequest is a generated schema type.
type SendBroadcastRequest struct {
	From        MailAddress                   `json:"from"`
	ReplyTo     []MailAddress                 `json:"replyTo,omitempty"`
	Template    SendBroadcastRequestTemplate  `json:"template"`
	Tracking    *SendBroadcastRequestTracking `json:"tracking,omitempty"`
	Attachments []Attachment                  `json:"attachments,omitempty"`
	Tags        []string                      `json:"tags,omitempty"`
	Headers     map[string]string             `json:"headers,omitempty"`
	Metadata    map[string]string             `json:"metadata,omitempty"`
	Messages    []SendBroadcastRequestMessage `json:"messages"`
}

// SendBroadcastResponse is a generated schema type.
type SendBroadcastResponse struct {
	Status      string `json:"status,omitempty"`
	BroadcastID string `json:"broadcastId,omitempty"`
}

// SendMessageRequest is a generated schema type.
type SendMessageRequest struct {
	From        MailAddress                 `json:"from"`
	To          []MailAddress               `json:"to"`
	Cc          []MailAddress               `json:"cc,omitempty"`
	Bcc         []MailAddress               `json:"bcc,omitempty"`
	ReplyTo     []MailAddress               `json:"replyTo,omitempty"`
	Subject     string                      `json:"subject,omitempty"`
	Html        string                      `json:"html,omitempty"`
	Text        string                      `json:"text,omitempty"`
	Template    *SendMessageRequestTemplate `json:"template,omitempty"`
	Tracking    *SendMessageRequestTracking `json:"tracking,omitempty"`
	Attachments []Attachment                `json:"attachments,omitempty"`
	Tags        []string                    `json:"tags,omitempty"`
	Headers     map[string]string           `json:"headers,omitempty"`
	Metadata    map[string]string           `json:"metadata,omitempty"`
}

// SendMessageResponse is a generated schema type.
//
// It is one of SendMessageAcceptedResponse, SendMessageFailedResponse, so it carries every variant's
// fields; those the response didn't include are left at their zero values.
type SendMessageResponse struct {
	Status       string                       `json:"status,omitempty"`
	MessageID    string                       `json:"messageId,omitempty"`
	Suppressions []string                     `json:"suppressions,omitempty"`
	ErrorCode    string                       `json:"errorCode,omitempty"`
	ErrorMessage string                       `json:"errorMessage,omitempty"`
	Errors       map[string][]ValidationError `json:"errors,omitempty"`
}

// SendMessageAcceptedResponse is a generated schema type.
type SendMessageAcceptedResponse struct {
	Status       string   `json:"status,omitempty"`
	MessageID    string   `json:"messageId,omitempty"`
	Suppressions []string `json:"suppressions,omitempty"`
}

// SendMessageFailedResponse is a generated schema type.
type SendMessageFailedResponse struct {
	Status       string                       `json:"status"`
	ErrorCode    string                       `json:"errorCode"`
	ErrorMessage string                       `json:"errorMessage"`
	Errors       map[string][]ValidationError `json:"errors,omitempty"`
}

// SendMessageBatchRequest is a generated schema type.
type SendMessageBatchRequest struct {
	Validation BatchValidationMode  `json:"validation,omitempty"`
	Requests   []SendMessageRequest `json:"requests"`
}

// SendMessageBatchResponse is a generated schema type.
type SendMessageBatchResponse struct {
	Responses []SendMessageResponse `json:"responses"`
}

// BroadcastResponse is a generated schema type.
type BroadcastResponse struct {
	ID         string          `json:"id"`
	CreatedAt  time.Time       `json:"createdAt"`
	Status     BroadcastStatus `json:"status"`
	Subject    string          `json:"subject"`
	Completion string          `json:"completion"`
	Messages   int             `json:"messages"`
}

// BroadcastDetailsResponse is a generated schema type.
type BroadcastDetailsResponse struct {
	ID         string              `json:"id"`
	CreatedAt  time.Time           `json:"createdAt"`
	Status     BroadcastStatus     `json:"status"`
	Subject    string              `json:"subject"`
	Completion string              `json:"completion"`
	Messages   int                 `json:"messages"`
	Failed     int                 `json:"failed"`
	Suppressed int                 `json:"suppressed"`
	Content    BroadcastContent    `json:"content"`
	Tracking   BroadcastTracking   `json:"tracking"`
	Statistics BroadcastStatistics `json:"statistics"`
}

// BroadcastContent is a generated schema type.
type BroadcastContent struct {
	From        *MailAddress                 `json:"from,omitempty"`
	ReplyTo     []MailAddress                `json:"replyTo,omitempty"`
	Template    *BroadcastContentTemplate    `json:"template,omitempty"`
	Attachments []BroadcastContentAttachment `json:"attachments,omitempty"`
	Tags        []string                     `json:"tags,omitempty"`
	Headers     map[string]string            `json:"headers,omitempty"`
	Metadata    map[string]string            `json:"metadata,omitempty"`
}

// BroadcastTracking is a generated schema type.
type BroadcastTracking struct {
	Opens bool `json:"opens"`
	Links bool `json:"links"`
}

// BroadcastStatistics is a generated schema type.
type BroadcastStatistics struct {
	Sent         int `json:"sent"`
	Delivered    int `json:"delivered"`
	Bounced      int `json:"bounced"`
	Opened       int `json:"opened"`
	Clicked      int `json:"clicked"`
	Complained   int `json:"complained"`
	Unsubscribed int `json:"unsubscribed"`
}

// BroadcastFailureResponse is a generated schema type.
type BroadcastFailureResponse struct {
	Recipients   RecipientHeaders `json:"recipients"`
	MessageIndex int              `json:"messageIndex"`
	ErrorCode    string           `json:"errorCode"`
	ErrorMessage string           `json:"errorMessage"`
}

// RecipientHeaders is a generated schema type.
type RecipientHeaders struct {
	To  []MailAddress `json:"to"`
	Cc  []MailAddress `json:"cc,omitempty"`
	Bcc []MailAddress `json:"bcc,omitempty"`
}

// PaginatedResponseOfBroadcast is a generated schema type.
type PaginatedResponseOfBroadcast struct {
	TotalCount int                 `json:"totalCount"`
	Results    []BroadcastResponse `json:"results"`
}

// PaginatedResponseOfBroadcastFailure is a generated schema type.
type PaginatedResponseOfBroadcastFailure struct {
	TotalCount int                        `json:"totalCount"`
	Results    []BroadcastFailureResponse `json:"results"`
}

// PaginatedResponseOfBroadcastSuppression is a generated schema type.
type PaginatedResponseOfBroadcastSuppression struct {
	TotalCount int      `json:"totalCount"`
	Results    []string `json:"results"`
}

// DeliveryStats is a generated schema type.
type DeliveryStats struct {
	Sent         int `json:"sent,omitempty"`
	Delivered    int `json:"delivered,omitempty"`
	Opened       int `json:"opened,omitempty"`
	Clicked      int `json:"clicked,omitempty"`
	Bounced      int `json:"bounced,omitempty"`
	Unsubscribed int `json:"unsubscribed,omitempty"`
	Complained   int `json:"complained,omitempty"`
}

// StatisticsTotalsResponse is a generated schema type.
type StatisticsTotalsResponse struct {
	Transactional *DeliveryStats `json:"transactional,omitempty"`
	Broadcast     *DeliveryStats `json:"broadcast,omitempty"`
}

// StatisticsDailyResponse is a generated schema type.
type StatisticsDailyResponse struct {
	Results []StatisticsDailyResponseResult `json:"results,omitempty"`
}

// StatisticsHourlyResponse is a generated schema type.
type StatisticsHourlyResponse struct {
	Results []StatisticsHourlyResponseResult `json:"results,omitempty"`
}

// PaginatedResponseOfSuppressionResponse is a generated schema type.
type PaginatedResponseOfSuppressionResponse struct {
	TotalCount int                   `json:"totalCount"`
	Results    []SuppressionResponse `json:"results"`
}

// SuppressionResponse is a generated schema type.
type SuppressionResponse struct {
	Email     string            `json:"email"`
	Reason    SuppressionReason `json:"reason"`
	CreatedAt time.Time         `json:"createdAt"`
}

// CreateSuppressionsRequest is a generated schema type.
type CreateSuppressionsRequest struct {
	ChannelID string   `json:"channelId"`
	MailType  MailType `json:"mailType"`
	Emails    []string `json:"emails"`
}

// CreateSuppressionsResponse is a generated schema type.
type CreateSuppressionsResponse struct {
	Results []SuppressionResult `json:"results"`
}

// SuppressionResult is a generated schema type.
type SuppressionResult struct {
	Email   string `json:"email"`
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

// RemoveSuppressionsRequest is a generated schema type.
type RemoveSuppressionsRequest struct {
	ChannelID string   `json:"channelId"`
	MailType  MailType `json:"mailType"`
	Emails    []string `json:"emails"`
}

// RemoveSuppressionsResponse is a generated schema type.
type RemoveSuppressionsResponse struct {
	Results []RemoveSuppressionResult `json:"results"`
}

// RemoveSuppressionResult is a generated schema type.
type RemoveSuppressionResult struct {
	Email   string `json:"email"`
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

// CreateTemplateRequest At least one of html, mjml or text must be supplied. Supplying both html and mjml in  the same request is rejected - mjml content will be rendered to html. Providing raw html will override any mjml content stored on the template.
type CreateTemplateRequest struct {
	Name       string   `json:"name"`
	Subject    string   `json:"subject"`
	Html       string   `json:"html,omitempty"`
	Mjml       string   `json:"mjml,omitempty"`
	Text       string   `json:"text,omitempty"`
	ChannelIds []string `json:"channelIds,omitempty"`
}

// UpdateTemplateRequest Only provided fields are changed - an omitted field leaves the existing value unchanged. Supplying both html and mjml in the same request is rejected, as is an update that would leave the template with no html or text content. Supply version to make the update conditional - without it, the last write wins.
type UpdateTemplateRequest struct {
	Name       string   `json:"name,omitempty"`
	Subject    string   `json:"subject,omitempty"`
	Html       string   `json:"html,omitempty"`
	Mjml       string   `json:"mjml,omitempty"`
	Text       string   `json:"text,omitempty"`
	ChannelIds []string `json:"channelIds,omitempty"`
	Version    int64    `json:"version,omitempty"`

	// NullFields names fields to send as null, which clears them: "html", "mjml", "text", "channelIds".
	// A field named here is sent as null even if it is also set.
	NullFields []string `json:"-"`
}

// MarshalJSON sends the fields named in NullFields as null.
func (r UpdateTemplateRequest) MarshalJSON() ([]byte, error) {
	type plain UpdateTemplateRequest // drops this method, so encoding doesn't recurse
	return marshalWithNulls(plain(r), r.NullFields, "html", "mjml", "text", "channelIds")
}

// RenderTemplateRequest is a generated schema type.
type RenderTemplateRequest struct {
	InlineStyles *bool          `json:"inlineStyles,omitempty"`
	Data         map[string]any `json:"data,omitempty"`
}

// RenderDraftRequest Supplying both html and mjml in the same request is rejected.
type RenderDraftRequest struct {
	Subject      string         `json:"subject"`
	Html         string         `json:"html,omitempty"`
	Mjml         string         `json:"mjml,omitempty"`
	Text         string         `json:"text,omitempty"`
	InlineStyles *bool          `json:"inlineStyles,omitempty"`
	Data         map[string]any `json:"data,omitempty"`
}

// TemplateResponse is a generated schema type.
type TemplateResponse struct {
	ID         string    `json:"id"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
	Version    int64     `json:"version"`
	Name       string    `json:"name"`
	Subject    string    `json:"subject"`
	Html       string    `json:"html,omitempty"`
	Mjml       string    `json:"mjml,omitempty"`
	Text       string    `json:"text,omitempty"`
	ChannelIds []string  `json:"channelIds,omitempty"`
}

// TemplateSummaryResponse is a generated schema type.
type TemplateSummaryResponse struct {
	ID         string    `json:"id"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
	Name       string    `json:"name"`
	Subject    string    `json:"subject"`
	ChannelIds []string  `json:"channelIds,omitempty"`
}

// RenderTemplateResponse is a generated schema type.
type RenderTemplateResponse struct {
	Subject string `json:"subject"`
	Html    string `json:"html,omitempty"`
	Text    string `json:"text,omitempty"`
}

// PaginatedResponseOfTemplateSummaryResponse is a generated schema type.
type PaginatedResponseOfTemplateSummaryResponse struct {
	TotalCount int                       `json:"totalCount"`
	Results    []TemplateSummaryResponse `json:"results"`
}

// CreateWebhookRequest Request body for creating a new webhook.
type CreateWebhookRequest struct {
	URL               string          `json:"url"`
	Events            []WebhookEvent  `json:"events"`
	ChannelID         string          `json:"channelId,omitempty"`
	AdditionalHeaders []WebhookHeader `json:"additionalHeaders,omitempty"`
	Enabled           *bool           `json:"enabled,omitempty"`
}

// WebhookHeader A custom HTTP header to include in webhook deliveries.
type WebhookHeader struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// PaginationResultOfWebhookResponse Paginated list of webhooks.
type PaginationResultOfWebhookResponse struct {
	Results    []WebhookResponse `json:"results"`
	TotalCount int               `json:"totalCount"`
}

// UpdateWebhookRequest Request body for updating a webhook. Only provided fields are changed.
type UpdateWebhookRequest struct {
	URL               string          `json:"url,omitempty"`
	Events            []WebhookEvent  `json:"events,omitempty"`
	ChannelID         string          `json:"channelId,omitempty"`
	AdditionalHeaders []WebhookHeader `json:"additionalHeaders,omitempty"`
	Enabled           *bool           `json:"enabled,omitempty"`

	// NullFields names fields to send as null, which clears them: "channelId", "additionalHeaders".
	// A field named here is sent as null even if it is also set.
	NullFields []string `json:"-"`
}

// MarshalJSON sends the fields named in NullFields as null.
func (r UpdateWebhookRequest) MarshalJSON() ([]byte, error) {
	type plain UpdateWebhookRequest // drops this method, so encoding doesn't recurse
	return marshalWithNulls(plain(r), r.NullFields, "channelId", "additionalHeaders")
}

// WebhookResponse Webhook configuration properties.
type WebhookResponse struct {
	ID                string               `json:"id,omitempty"`
	ChannelID         string               `json:"channelId,omitempty"`
	URL               string               `json:"url,omitempty"`
	PayloadSigningKey string               `json:"payloadSigningKey,omitempty"`
	Enabled           bool                 `json:"enabled,omitempty"`
	AdditionalHeaders []WebhookHeader      `json:"additionalHeaders,omitempty"`
	Events            []WebhookEvent       `json:"events,omitempty"`
	LastResponse      *WebhookLastResponse `json:"lastResponse,omitempty"`
}

// WebhookLastResponse The most recent delivery outcome recorded for a webhook.
type WebhookLastResponse struct {
	StatusCode int       `json:"statusCode,omitempty"`
	Error      string    `json:"error,omitempty"`
	At         time.Time `json:"at,omitempty"`
}

// WebhookPayloadCommon Fields common to every webhook payload.
type WebhookPayloadCommon struct {
	Timestamp time.Time `json:"timestamp,omitempty"`
}

// DeliveryWebhookPayloadCommon Fields common to every delivery webhook payload.
type DeliveryWebhookPayloadCommon struct {
	MessageID string            `json:"messageId,omitempty"`
	ChannelID string            `json:"channelId,omitempty"`
	MailType  MailType          `json:"mailType,omitempty"`
	Subject   string            `json:"subject,omitempty"`
	Tags      []string          `json:"tags,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	Timestamp time.Time         `json:"timestamp,omitempty"`
}

// MessageAcceptedWebhookPayload Payload delivered for the `message-accepted` event.
type MessageAcceptedWebhookPayload struct {
	EventType  string            `json:"eventType"`
	Recipients []string          `json:"recipients"`
	MessageID  string            `json:"messageId"`
	ChannelID  string            `json:"channelId"`
	MailType   MailType          `json:"mailType"`
	Subject    string            `json:"subject,omitempty"`
	Tags       []string          `json:"tags,omitempty"`
	Metadata   map[string]string `json:"metadata,omitempty"`
	Timestamp  time.Time         `json:"timestamp"`
}

// MessageProcessedWebhookPayload Payload delivered for the `message-processed` event.
type MessageProcessedWebhookPayload struct {
	EventType  string            `json:"eventType"`
	Recipients []string          `json:"recipients"`
	MessageID  string            `json:"messageId"`
	ChannelID  string            `json:"channelId"`
	MailType   MailType          `json:"mailType"`
	Subject    string            `json:"subject,omitempty"`
	Tags       []string          `json:"tags,omitempty"`
	Metadata   map[string]string `json:"metadata,omitempty"`
	Timestamp  time.Time         `json:"timestamp"`
}

// EmailDeliveredWebhookPayload Payload delivered for the `email-delivered` event.
type EmailDeliveredWebhookPayload struct {
	EventType string            `json:"eventType"`
	Details   *DeliveredDetails `json:"details,omitempty"`
	Recipient string            `json:"recipient"`
	MessageID string            `json:"messageId"`
	ChannelID string            `json:"channelId"`
	MailType  MailType          `json:"mailType"`
	Subject   string            `json:"subject,omitempty"`
	Tags      []string          `json:"tags,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	Timestamp time.Time         `json:"timestamp"`
}

// EmailBouncedWebhookPayload Payload delivered for the `email-bounced` event.
type EmailBouncedWebhookPayload struct {
	EventType string            `json:"eventType"`
	Details   *BouncedDetails   `json:"details,omitempty"`
	Recipient string            `json:"recipient"`
	MessageID string            `json:"messageId"`
	ChannelID string            `json:"channelId"`
	MailType  MailType          `json:"mailType"`
	Subject   string            `json:"subject,omitempty"`
	Tags      []string          `json:"tags,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	Timestamp time.Time         `json:"timestamp"`
}

// EmailOpenedWebhookPayload Payload delivered for the `email-opened` event.
type EmailOpenedWebhookPayload struct {
	EventType string            `json:"eventType"`
	Details   *OpenedDetails    `json:"details,omitempty"`
	Recipient string            `json:"recipient"`
	MessageID string            `json:"messageId"`
	ChannelID string            `json:"channelId"`
	MailType  MailType          `json:"mailType"`
	Subject   string            `json:"subject,omitempty"`
	Tags      []string          `json:"tags,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	Timestamp time.Time         `json:"timestamp"`
}

// LinkClickedWebhookPayload Payload delivered for the `link-clicked` event.
type LinkClickedWebhookPayload struct {
	EventType string            `json:"eventType"`
	Details   *ClickedDetails   `json:"details,omitempty"`
	Recipient string            `json:"recipient"`
	MessageID string            `json:"messageId"`
	ChannelID string            `json:"channelId"`
	MailType  MailType          `json:"mailType"`
	Subject   string            `json:"subject,omitempty"`
	Tags      []string          `json:"tags,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	Timestamp time.Time         `json:"timestamp"`
}

// RecipientComplainedWebhookPayload Payload delivered for the `recipient-complained` event.
type RecipientComplainedWebhookPayload struct {
	EventType string             `json:"eventType"`
	Details   *ComplainedDetails `json:"details,omitempty"`
	Recipient string             `json:"recipient"`
	MessageID string             `json:"messageId"`
	ChannelID string             `json:"channelId"`
	MailType  MailType           `json:"mailType"`
	Subject   string             `json:"subject,omitempty"`
	Tags      []string           `json:"tags,omitempty"`
	Metadata  map[string]string  `json:"metadata,omitempty"`
	Timestamp time.Time          `json:"timestamp"`
}

// RecipientUnsubscribedWebhookPayload Payload delivered for the `recipient-unsubscribed` event.
type RecipientUnsubscribedWebhookPayload struct {
	EventType string               `json:"eventType"`
	Details   *UnsubscribedDetails `json:"details,omitempty"`
	Recipient string               `json:"recipient"`
	MessageID string               `json:"messageId"`
	ChannelID string               `json:"channelId"`
	MailType  MailType             `json:"mailType"`
	Subject   string               `json:"subject,omitempty"`
	Tags      []string             `json:"tags,omitempty"`
	Metadata  map[string]string    `json:"metadata,omitempty"`
	Timestamp time.Time            `json:"timestamp"`
}

// RecipientResubscribedWebhookPayload Payload delivered for the `recipient-resubscribed` event.
type RecipientResubscribedWebhookPayload struct {
	EventType string               `json:"eventType"`
	Details   *ResubscribedDetails `json:"details,omitempty"`
	Recipient string               `json:"recipient"`
	MessageID string               `json:"messageId"`
	ChannelID string               `json:"channelId"`
	MailType  MailType             `json:"mailType"`
	Subject   string               `json:"subject,omitempty"`
	Tags      []string             `json:"tags,omitempty"`
	Metadata  map[string]string    `json:"metadata,omitempty"`
	Timestamp time.Time            `json:"timestamp"`
}

// RecipientEventFields Fields shared by per-recipient sending events (email-delivered,  email-bounced, email-opened, link-clicked, recipient-complained,  recipient-unsubscribed, recipient-resubscribed).
type RecipientEventFields struct {
	Recipient string `json:"recipient"`
}

// ClientDetails The mail client the recipient engaged with the message from.
type ClientDetails struct {
	Family  string `json:"family,omitempty"`
	Version string `json:"version,omitempty"`
}

// DeviceDetails The device the recipient engaged with the message from.
type DeviceDetails struct {
	Brand  string `json:"brand,omitempty"`
	Family string `json:"family,omitempty"`
	Model  string `json:"model,omitempty"`
}

// EngagementDetails Fields shared by the engagement events (email-opened, link-clicked).  Individual fields are omitted when the information is unavailable.
type EngagementDetails struct {
	Ip          string         `json:"ip,omitempty"`
	Country     string         `json:"country,omitempty"`
	CountryCode string         `json:"countryCode,omitempty"`
	Client      *ClientDetails `json:"client,omitempty"`
	Device      *DeviceDetails `json:"device,omitempty"`
}

// DeliveredDetails Details of an `email-delivered` event.
type DeliveredDetails struct {
	Response string `json:"response,omitempty"`
}

// BouncedDetails Details of an `email-bounced` event.
type BouncedDetails struct {
	Type    string `json:"type,omitempty"`
	SubType string `json:"subType,omitempty"`
	Code    string `json:"code,omitempty"`
}

// OpenedDetails Details of an `email-opened` event.
type OpenedDetails struct {
	Ip          string         `json:"ip,omitempty"`
	Country     string         `json:"country,omitempty"`
	CountryCode string         `json:"countryCode,omitempty"`
	Client      *ClientDetails `json:"client,omitempty"`
	Device      *DeviceDetails `json:"device,omitempty"`
}

// ClickedDetails Details of a `link-clicked` event.
type ClickedDetails struct {
	Link        string         `json:"link,omitempty"`
	Ip          string         `json:"ip,omitempty"`
	Country     string         `json:"country,omitempty"`
	CountryCode string         `json:"countryCode,omitempty"`
	Client      *ClientDetails `json:"client,omitempty"`
	Device      *DeviceDetails `json:"device,omitempty"`
}

// ComplainedDetails Details of a `recipient-complained` event.
type ComplainedDetails struct {
	Type string `json:"type,omitempty"`
}

// UnsubscribedDetails Details of a `recipient-unsubscribed` event.
type UnsubscribedDetails struct {
	Ip string `json:"ip,omitempty"`
}

// ResubscribedDetails Details of a `recipient-resubscribed` event.
type ResubscribedDetails struct {
	Ip string `json:"ip,omitempty"`
}

// DomainPayloadCommon Fields common to every domain webhook payload.
type DomainPayloadCommon struct {
	DomainID      string    `json:"domainId,omitempty"`
	DomainName    string    `json:"domainName,omitempty"`
	DnsRecordHost string    `json:"dnsRecordHost,omitempty"`
	Timestamp     time.Time `json:"timestamp,omitempty"`
}

// DomainKeyVerifiedPayload Payload delivered when a domain key is verified.
type DomainKeyVerifiedPayload struct {
	EventType     string    `json:"eventType"`
	DomainID      string    `json:"domainId"`
	DomainName    string    `json:"domainName"`
	DnsRecordHost string    `json:"dnsRecordHost"`
	Timestamp     time.Time `json:"timestamp"`
}

// DomainKeyVerificationFailedPayload Payload delivered when a domain key verification fails.
type DomainKeyVerificationFailedPayload struct {
	EventType     string    `json:"eventType"`
	DomainID      string    `json:"domainId"`
	DomainName    string    `json:"domainName"`
	DnsRecordHost string    `json:"dnsRecordHost"`
	Timestamp     time.Time `json:"timestamp"`
}

// ReturnPathDomainVerifiedPayload Payload delivered when a return path domain is verified.
type ReturnPathDomainVerifiedPayload struct {
	EventType     string    `json:"eventType"`
	DomainID      string    `json:"domainId"`
	DomainName    string    `json:"domainName"`
	DnsRecordHost string    `json:"dnsRecordHost"`
	Timestamp     time.Time `json:"timestamp"`
}

// ReturnPathDomainVerificationFailedPayload Payload delivered when a return path domain verification fails.
type ReturnPathDomainVerificationFailedPayload struct {
	EventType     string    `json:"eventType"`
	DomainID      string    `json:"domainId"`
	DomainName    string    `json:"domainName"`
	DnsRecordHost string    `json:"dnsRecordHost"`
	Timestamp     time.Time `json:"timestamp"`
}

// MessageDetailsResponseAttachment is an inline schema extracted from its parent type.
type MessageDetailsResponseAttachment struct {
	FileName    string  `json:"fileName"`
	Disposition string  `json:"disposition"`
	Size        float64 `json:"size"`
}

// MessageDetailsResponseTracking is an inline schema extracted from its parent type.
type MessageDetailsResponseTracking struct {
	Links bool `json:"links"`
	Opens bool `json:"opens"`
}

// MessageDetailsResponseEvent is an inline schema extracted from its parent type.
type MessageDetailsResponseEvent struct {
	EventID    string         `json:"eventId"`
	EventType  EventType      `json:"eventType"`
	Timestamp  time.Time      `json:"timestamp"`
	Recipients []string       `json:"recipients"`
	Details    map[string]any `json:"details,omitempty"`
}

// SendBroadcastRequestTemplate is an inline schema extracted from its parent type.
type SendBroadcastRequestTemplate struct {
	ID           string         `json:"id,omitempty"`
	Subject      string         `json:"subject,omitempty"`
	Html         string         `json:"html,omitempty"`
	Text         string         `json:"text,omitempty"`
	InlineStyles *bool          `json:"inlineStyles,omitempty"`
	Data         map[string]any `json:"data,omitempty"`
	Mode         TemplateMode   `json:"mode,omitempty"`
}

// SendBroadcastRequestTracking is an inline schema extracted from its parent type.
type SendBroadcastRequestTracking struct {
	Opens *bool `json:"opens,omitempty"`
	Links *bool `json:"links,omitempty"`
}

// SendBroadcastRequestMessage is an inline schema extracted from its parent type.
type SendBroadcastRequestMessage struct {
	To       []MailAddress     `json:"to"`
	Cc       []MailAddress     `json:"cc,omitempty"`
	Bcc      []MailAddress     `json:"bcc,omitempty"`
	Tags     []string          `json:"tags,omitempty"`
	Headers  map[string]string `json:"headers,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
	Data     map[string]any    `json:"data,omitempty"`
}

// SendMessageRequestTemplate is an inline schema extracted from its parent type.
type SendMessageRequestTemplate struct {
	ID           string         `json:"id,omitempty"`
	Subject      string         `json:"subject,omitempty"`
	Html         string         `json:"html,omitempty"`
	Text         string         `json:"text,omitempty"`
	InlineStyles *bool          `json:"inlineStyles,omitempty"`
	Data         map[string]any `json:"data,omitempty"`
	Mode         TemplateMode   `json:"mode,omitempty"`
}

// SendMessageRequestTracking is an inline schema extracted from its parent type.
type SendMessageRequestTracking struct {
	Opens *bool `json:"opens,omitempty"`
	Links *bool `json:"links,omitempty"`
}

// BroadcastContentTemplate is an inline schema extracted from its parent type.
type BroadcastContentTemplate struct {
	Subject string `json:"subject"`
	Html    string `json:"html,omitempty"`
	Text    string `json:"text,omitempty"`
}

// BroadcastContentAttachment is an inline schema extracted from its parent type.
type BroadcastContentAttachment struct {
	FileName    string                `json:"fileName"`
	Disposition AttachmentDisposition `json:"disposition"`
	Size        int                   `json:"size"`
}

// StatisticsDailyResponseResult is an inline schema extracted from its parent type.
type StatisticsDailyResponseResult struct {
	Timestamp     string         `json:"timestamp,omitempty"`
	Transactional *DeliveryStats `json:"transactional,omitempty"`
	Broadcast     *DeliveryStats `json:"broadcast,omitempty"`
}

// StatisticsHourlyResponseResult is an inline schema extracted from its parent type.
type StatisticsHourlyResponseResult struct {
	Timestamp     time.Time      `json:"timestamp,omitempty"`
	Transactional *DeliveryStats `json:"transactional,omitempty"`
	Broadcast     *DeliveryStats `json:"broadcast,omitempty"`
}
