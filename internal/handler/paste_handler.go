package handler

import (
	"errors"
	"html/template"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"gopaste/internal/models"
	"gopaste/internal/service"
)

type Templates struct {
	index    *template.Template
	paste    *template.Template
	notFound *template.Template
}

func LoadTemplates() *Templates {
	must := func(files ...string) *template.Template {
		t, err := template.ParseFiles(files...)
		if err != nil {
			log.Fatalf("failed to parse templates %v: %v", files, err)
		}
		return t
	}
	return &Templates{
		index:    must("templates/base.html", "templates/index.html"),
		paste:    must("templates/base.html", "templates/paste.html"),
		notFound: must("templates/base.html", "templates/404.html"),
	}
}

type PasteHandler struct {
	svc  service.PasteService
	tmpl *Templates
}

func NewPasteHandler(svc service.PasteService, tmpl *Templates) *PasteHandler {
	return &PasteHandler{svc: svc, tmpl: tmpl}
}

func (h *PasteHandler) Index(c *gin.Context) {
	h.render(c, http.StatusOK, h.tmpl.index, nil)
}

func (h *PasteHandler) Create(c *gin.Context) {
	req := service.CreateRequest{
		Title:     c.PostForm("title"),
		Content:   c.PostForm("content"),
		Language:  c.PostForm("language"),
		Expiry:    c.PostForm("expiry"),
		IsPrivate: c.PostForm("is_private") == "on",
	}
	if req.Content == "" {
		h.render(c, http.StatusBadRequest, h.tmpl.index, gin.H{"error": "Content is required"})
		return
	}
	paste, err := h.svc.CreatePaste(c.ClientIP(), req)
	if err != nil {
		if errors.Is(err, service.ErrRateLimited) {
			h.render(c, http.StatusTooManyRequests, h.tmpl.index, gin.H{"error": "Rate limit exceeded. Try again in a minute."})
			return
		}
		h.render(c, http.StatusInternalServerError, h.tmpl.index, gin.H{"error": "Failed to create paste"})
		return
	}
	c.Redirect(http.StatusFound, "/p/"+paste.Slug)
}

func (h *PasteHandler) View(c *gin.Context) {
	paste, err := h.svc.GetPaste(c.Param("slug"))
	if err != nil {
		h.render(c, http.StatusNotFound, h.tmpl.notFound, nil)
		return
	}
	h.render(c, http.StatusOK, h.tmpl.paste, pasteViewModel(paste))
}

func (h *PasteHandler) Raw(c *gin.Context) {
	paste, err := h.svc.GetPaste(c.Param("slug"))
	if err != nil {
		c.String(http.StatusNotFound, "paste not found")
		return
	}
	c.Header("Content-Type", "text/plain; charset=utf-8")
	c.String(http.StatusOK, paste.Content)
}

func (h *PasteHandler) render(c *gin.Context, status int, t *template.Template, data any) {
	c.Status(status)
	c.Header("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(c.Writer, "base", data); err != nil {
		c.String(http.StatusInternalServerError, "template error: "+err.Error())
	}
}

type pasteView struct {
	*models.Paste
	DisplayTitle  string
	LanguageBadge string
	ExpiryBadge   string
	FormattedDate string
}

func pasteViewModel(p *models.Paste) *pasteView {
	title := p.Title
	if title == "" {
		title = "Untitled"
	}
	lang := p.Language
	if lang == "" {
		lang = "plaintext"
	}
	expiry := "Never"
	if p.ExpiresAt != nil {
		remaining := time.Until(*p.ExpiresAt)
		switch {
		case remaining > 6*24*time.Hour:
			expiry = "7 days"
		case remaining > 23*time.Hour:
			expiry = "1 day"
		default:
			expiry = "1 hour"
		}
	}
	return &pasteView{
		Paste:         p,
		DisplayTitle:  title,
		LanguageBadge: lang,
		ExpiryBadge:   expiry,
		FormattedDate: p.CreatedAt.UTC().Format("Jan 2, 2006"),
	}
}
