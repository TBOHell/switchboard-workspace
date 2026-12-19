package core

import (
	"context"
	"github.com/TBOHell/switchboard-workspace/internal/knowledge"
)

// conceptReader belongs to one foreground owner session. The cache cannot
// substitute for consent or for checking the bytes of the current revision.
type conceptReader struct {
	owner *OwnerRead
	index *knowledge.Index
}

func (c *conceptReader) load(ctx context.Context, s Sessions, o *OwnerRead) (*knowledge.Index, error) {
	if o == nil || c.owner != o {
		*c = conceptReader{}
	}
	if o == nil {
		return nil, ErrNotAuthorized
	}
	r, session, _, err := o.Resolve(ctx, o.project, o.asset)
	if err != nil {
		*c = conceptReader{}
		return nil, err
	}
	access := boundRead{o.Resolve, o.project, o.asset, o.resource, session.SessionID}
	rev, data, err := s.currentText(ctx, o.registry, r, access, nil)
	if err != nil {
		*c = conceptReader{}
		return nil, err
	}
	if c.index != nil && c.index.Revision == rev {
		return c.index, nil
	}
	idx, err := knowledge.Extract(ctx, o.project, rev, data)
	if err != nil {
		return nil, err
	}
	*c = conceptReader{o, idx}
	return idx, nil
}

func (c *conceptReader) verify(ctx context.Context, s Sessions, e knowledge.Evidence) error {
	o := c.owner
	if o == nil || c.index == nil || e.Revision != c.index.Revision {
		return ErrNotAuthorized
	}
	r, session, _, err := o.Resolve(ctx, o.project, o.asset)
	if err != nil {
		return err
	}
	access := boundRead{o.Resolve, o.project, o.asset, o.resource, session.SessionID}
	text, err := s.inspectReference(ctx, o.registry, r, access, textHit{Revision: e.Revision, Line: e.Line, Start: e.Start, End: e.End, Quote: e.Text}, 2048)
	if err != nil || text != e.Text {
		*c = conceptReader{}
		return ErrNotAuthorized
	}
	return nil
}
