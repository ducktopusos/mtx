// Package blocks holds the parsed Matrix Block Kit and legacy attachment
// data carried on a message. The engine builds these from Matrix payloads
// and the TUI renders them (internal/ui/messages/blockkit).
package blocks

// Block is a layout block. The unexported blockType()
// method seals the interface to this package so external packages
// cannot accidentally implement it.
type Block interface {
	blockType() string
}

// TypeName is the block type string for b ("section", "header",
// ..., or the original type of an UnknownBlock).
func TypeName(b Block) string { return b.blockType() }

// SectionBlock is the Matrix `section` block: a body of mrkdwn text,
// optionally with a 2-column field grid and/or a single accessory
// rendered to the right of the body.
type SectionBlock struct {
	// BlockID is block ID. A pressable accessory echoes it.
	BlockID   string
	Text      string           // resolved mrkdwn (or plain) text; empty if absent
	Fields    []string         // each field is mrkdwn; rendered in a 2-col grid
	Accessory AccessoryElement // nil if absent
}

func (SectionBlock) blockType() string { return "section" }

// HeaderBlock is the Matrix `header` block: bold, primary-colored,
// single-line plain text.
type HeaderBlock struct {
	Text string
}

func (HeaderBlock) blockType() string { return "header" }

// ContextBlock is the Matrix `context` block: a single line mixing
// inline text (mrkdwn or plain) and small inline images. Order is
// preserved.
type ContextBlock struct {
	Elements []ContextElement
}

func (ContextBlock) blockType() string { return "context" }

// ContextElement is one item inside a ContextBlock. Exactly one of
// Text or ImageURL is set.
type ContextElement struct {
	Text     string // mrkdwn or plain
	ImageURL string // raw URL; rendered as a 1-row inline image
	AltText  string // alt for image elements (used as fallback)
}

// DividerBlock is the Matrix `divider` block: a full-width horizontal
// rule.
type DividerBlock struct{}

func (DividerBlock) blockType() string { return "divider" }

// ImageBlock is the Matrix `image` block: a full-width image with an
// optional title.
type ImageBlock struct {
	URL    string
	Title  string // optional title shown above the image
	Alt    string // fallback when the image cannot be rendered
	Width  int    // pixel width if known (0 if not)
	Height int    // pixel height if known (0 if not)
}

func (ImageBlock) blockType() string { return "image" }

// ActionsBlock is the Matrix `actions` block: a row of interactive
// elements. We render them as muted, non-interactive labels.
type ActionsBlock struct {
	// BlockID is block ID. A pressed button echoes it, so it
	// identifies the block the action came from.
	BlockID  string
	Elements []ActionElement
}

func (ActionsBlock) blockType() string { return "actions" }

// UnknownBlock is the catch-all for any block type the package does
// not handle. Its Type field is the original block type string
// (e.g. "video", "markdown", "file"). It renders as a single muted
// placeholder line.
type UnknownBlock struct {
	Type string
}

func (b UnknownBlock) blockType() string { return b.Type }

// TableBlock is the Matrix `table` block, which Matrix also produces
// when a `markdown` block contains a Markdown table. Rows holds each
// cell's plain text, row 0 being the header; Align holds each column's
// "left" / "center" / "right" (missing or "" means left). When it is
// in the message's leading run of rich_text and table blocks, it
// renders, like RichTextBlock, through the host body, keeping its place
// among the rich_text; otherwise blockkit.Render draws it in place (see
// blockkit.BodyBlocks).
type TableBlock struct {
	Rows  [][]string
	Align []string
}

func (TableBlock) blockType() string { return "table" }

// RichTextElement is a rich-text block element.
type RichTextElement interface{ richTextElement() }

type RichTextSection struct{ Elements []RichTextSectionElement }

func (*RichTextSection) richTextElement() {}

type RichTextList struct {
	Style    RichTextListElementType
	Indent   int
	Offset   int
	Border   int
	Elements []RichTextElement
}

func (*RichTextList) richTextElement() {}

type RichTextListElementType string

const (
	RTEListBullet  RichTextListElementType = "bullet"
	RTEListOrdered RichTextListElementType = "ordered"
)

type RichTextPreformatted struct {
	Elements []RichTextSectionElement
	Border   int
}

func (*RichTextPreformatted) richTextElement() {}

type RichTextQuote struct {
	Elements []RichTextSectionElement
	Border   int
}

func (*RichTextQuote) richTextElement() {}

type RichTextUnknown struct {
	Type     string
	Raw      string
	Elements []RichTextElement
}

func (*RichTextUnknown) richTextElement() {}

type RichTextSectionElement interface{ richTextSectionElement() }
type RichTextSectionTextStyle struct{ Bold, Italic, Strike, Code bool }
type RichTextSectionTextElement struct {
	Text  string
	Style *RichTextSectionTextStyle
}

func (*RichTextSectionTextElement) richTextSectionElement() {}

type RichTextSectionLinkElement struct {
	URL, Text string
	Style     *RichTextSectionTextStyle
}

func (*RichTextSectionLinkElement) richTextSectionElement() {}

type RichTextSectionUserElement struct {
	UserID string
	Style  *RichTextSectionTextStyle
}

func (*RichTextSectionUserElement) richTextSectionElement() {}

type RichTextSectionChannelElement struct {
	ChannelID string
	Style     *RichTextSectionTextStyle
}

func (*RichTextSectionChannelElement) richTextSectionElement() {}

type RichTextSectionUserGroupElement struct {
	UsergroupID string
	Style       *RichTextSectionTextStyle
}

func (*RichTextSectionUserGroupElement) richTextSectionElement() {}

type RichTextSectionBroadcastElement struct{ Range string }

func (*RichTextSectionBroadcastElement) richTextSectionElement() {}

type RichTextSectionEmojiElement struct {
	Name     string
	SkinTone int
	Unicode  string
	Style    *RichTextSectionTextStyle
}

func (*RichTextSectionEmojiElement) richTextSectionElement() {}

type RichTextSectionDateElement struct {
	Timestamp int
	Fallback  *string
}

func (*RichTextSectionDateElement) richTextSectionElement() {}

type RichTextSectionColorElement struct{ Value string }

func (*RichTextSectionColorElement) richTextSectionElement() {}

type RichTextSectionTeamElement struct{ TeamID string }

func (*RichTextSectionTeamElement) richTextSectionElement() {}

type RichTextSectionUnknownElement struct{ Type, Raw string }

func (*RichTextSectionUnknownElement) richTextSectionElement() {}

// RichTextBlock is a rich text block.
type RichTextBlock struct {
	Elements []RichTextElement
}

func (RichTextBlock) blockType() string { return "rich_text" }

// InputBlock is the Matrix `input` block of an app view (a form field).
// mtx cannot fill in forms yet, so it draws the field read-only: its
// label, the current value or placeholder, and the hint.
type InputBlock struct {
	BlockID string
	// Label is the field's plain-text label.
	Label string
	// Hint is the optional help line under the field.
	Hint string
	// Placeholder is what the app shows in an empty field.
	Placeholder string
	// Value is the field's initial value, when the view carries one.
	Value string
	// ElementKind is the Matrix element type ("plain_text_input",
	// "static_select", ...).
	ElementKind string
	Optional    bool
	Multiline   bool
}

func (InputBlock) blockType() string { return "input" }

// AccessoryElement is one of the supported section-accessory element
// kinds. The set is intentionally narrow: image accessories render via
// the image pipeline, all other element kinds render as muted labels.
type AccessoryElement interface {
	accessoryKind() string
}

// ImageAccessory is an `image` element used as a section accessory.
// Rendered via the image pipeline at a small fixed cap (4 rows × 8
// cols) regardless of the user's max_image_rows setting.
type ImageAccessory struct {
	URL     string
	AltText string
}

func (ImageAccessory) accessoryKind() string { return "image" }

// LabelAccessory is any non-image accessory element (button,
// overflow, *_select, datepicker, etc.) rendered as a muted label.
// Kind is the matrix-go element-type string ("button", "overflow",
// "static_select", etc.) so the renderer can pick the right glyph
// (e.g. ▾ for selects, ⋯ for overflow).
type LabelAccessory struct {
	Kind  string
	Label string // best-effort human label (button text, placeholder, current value)
	// A button accessory carries the same interaction identity as an
	// actions-block button; other kinds leave these empty.
	ActionID string
	Value    string
	URL      string
	Style    string
	Confirm  *ActionConfirm
}

func (LabelAccessory) accessoryKind() string { return "label" }

// ActionElement is one element inside an ActionsBlock. We use the
// same shape as LabelAccessory: kind + label.
type ActionElement struct {
	Kind  string
	Label string
	// ActionID identifies the element in an interaction; it is echoed
	// with the block's ID when the element is pressed.
	ActionID string
	// Value is the button's value, echoed on press.
	Value string
	// URL makes a button a link: pressing it opens the URL instead of
	// reporting an action to the app.
	URL string
	// Style is Matrix's button style ("primary", "danger"), empty for the
	// default style.
	Style string
	// Confirm is the button's confirmation step, nil when it has none.
	Confirm *ActionConfirm
}

// LegacyAttachment is one entry in Matrix's legacy `attachments` array.
// All fields are optional; render code must guard for empty values.
type LegacyAttachment struct {
	Color      string // "good"/"warning"/"danger" or 6-digit hex; "" → theme border
	Pretext    string // mrkdwn rendered above the colored bar
	Title      string
	TitleLink  string // if set, Title is rendered as an OSC-8 hyperlink
	Text       string // mrkdwn rendered inside the bar
	Fields     []LegacyField
	ImageURL   string // optional image rendered inside the bar at full inline width
	ThumbURL   string // optional small thumbnail rendered to the right of Text
	Footer     string
	FooterIcon string // tiny inline image rendered before Footer
	TS         int64  // unix seconds; 0 means absent
	// FromURL is the source URL of an unfurl or share. For a message
	// shared via Matrix's "Share message"/forward it is the original's
	// permalink, which appears nowhere in the sharing message's text.
	FromURL string
	// OriginalURL is the link an unfurl was made from (Matrix's
	// original_url). Some unfurls carry it instead of from_url.
	OriginalURL string
	AuthorName  string
	// Blocks holds Block Kit blocks nested inside the attachment.
	// Matrix's newer link-unfurl shape (Linear/Jira/GitHub issue
	// cards, etc.) carries all visible content here while
	// Title/Text/Fields are empty. Rendered inside the colored
	// stripe after the classic fields. nil when absent.
	Blocks []Block
	// ID is the attachment's numeric id, echoed back as attachment_id
	// when one of its Actions is pressed.
	ID int
	// CallbackID identifies the interaction to the app that posted it.
	CallbackID string
	// Actions are the legacy interactive buttons (and menus) on the
	// attachment. nil when absent.
	Actions []LegacyAction
}

// LegacyField is one entry in a LegacyAttachment's Fields slice.
// Short controls grid placement: two consecutive Short==true fields
// share a row.
type LegacyField struct {
	Title string
	Value string
	Short bool
}

// LegacyAction is one button (or menu) in a legacy attachment's
// `actions` array. Pressing it echoes the action back to Matrix as
// received, so every field Matrix sent is kept.
type LegacyAction struct {
	// ID is the action's "id". matrix-go does not decode it; the
	// WebSocket path fills it from the raw frame.
	ID    string
	Name  string
	Text  string // the button's label
	Type  string // "button" or "select"
	Value string
	Style string // "", "default", "primary" or "danger"
	// URL, when set, makes the button a link rather than a Matrix call.
	URL     string
	Confirm *ActionConfirm
}

// ActionConfirm is a legacy action's confirmation dialog.
type ActionConfirm struct {
	Title       string
	Text        string
	OKText      string
	DismissText string
}
