package homepage

// Public повертає те, що бачить відвідувач: без прихованого, а також без підбірок,
// кнопок, запитань і посилань розділів, чия плитка не активна.
func (c Content) Public() Content {
	closed := c.closedSections()
	out := Content{Blocks: make([]Block, 0, len(c.Blocks))}
	for _, b := range c.Blocks {
		if !b.Visible || b.Data == nil {
			continue
		}
		if data, ok := b.Data.public(closed); ok {
			b.Data = data
			out.Blocks = append(out.Blocks, b)
		}
	}
	out.Header.Links = publicLinks(c.Header.Links, closed)
	out.Footer = c.Footer
	out.Footer.Columns = make([]FooterColumn, 0, len(c.Footer.Columns))
	for _, col := range c.Footer.Columns {
		col.Links = publicLinks(col.Links, closed)
		if col.Visible && len(col.Links) > 0 {
			out.Footer.Columns = append(out.Footer.Columns, col)
		}
	}
	out.Footer.Contacts.Links = publicLinks(c.Footer.Contacts.Links, closed)
	out.Footer.Legal = publicLinks(c.Footer.Legal, closed)
	return out
}

// closedSections: стан плитки діє, навіть коли сам блок плиток приховано.
// Розділ без плитки вважається відкритим.
func (c Content) closedSections() map[string]bool {
	closed := map[string]bool{}
	active := map[string]bool{}
	for _, b := range c.Blocks {
		tiles, ok := b.Data.(*Tiles)
		if !ok {
			continue
		}
		for _, t := range tiles.Items {
			if t.Section == "" {
				continue
			}
			if t.State == TileActive {
				active[t.Section] = true
			} else {
				closed[t.Section] = true
			}
		}
	}
	for section := range active {
		delete(closed, section)
	}
	return closed
}

func publicLinks(links []Link, closed map[string]bool) []Link {
	return keep(links, func(l Link) bool { return l.Visible && !closed[l.Section] })
}

func keep[T any](items []T, ok func(T) bool) []T {
	out := make([]T, 0, len(items))
	for _, item := range items {
		if ok(item) {
			out = append(out, item)
		}
	}
	return out
}

func (d *Hero) public(map[string]bool) (BlockData, bool) {
	out := *d
	out.Image.Desktop.OriginalURL, out.Image.Desktop.Crop = "", nil
	out.Image.Mobile.OriginalURL, out.Image.Mobile.Crop = "", nil
	return &out, true
}
func (d *About) public(map[string]bool) (BlockData, bool)   { return d, true }
func (d *Quote) public(map[string]bool) (BlockData, bool)   { return d, true }
func (d *Reviews) public(map[string]bool) (BlockData, bool) { return d, true }

func (d *Collection) public(closed map[string]bool) (BlockData, bool) {
	return d, !closed[d.Section] && !closed[sourceSection[d.Source]]
}

func (d *Tiles) public(map[string]bool) (BlockData, bool) {
	out := *d
	out.Items = keep(d.Items, func(t Tile) bool { return t.State != TileHidden })
	for i, t := range out.Items {
		// Фото й адреса лишаються в адмінці: «незабаром» показує тільки іконку, назву та мітку.
		if t.State == TileSoon {
			out.Items[i] = Tile{ID: t.ID, Section: t.Section, State: t.State, Title: t.Title, Icon: t.Icon, Badge: t.Badge, Image: emptyImage()}
		} else {
			out.Items[i].Badge = ""
		}
	}
	return &out, len(out.Items) > 0
}

func (d *Audience) public(map[string]bool) (BlockData, bool) {
	out := *d
	out.Items = keep(d.Items, func(i AudienceItem) bool { return i.Visible })
	return &out, len(out.Items) > 0
}

func (d *Join) public(closed map[string]bool) (BlockData, bool) {
	out := *d
	out.Items = publicLinks(d.Items, closed)
	return &out, len(out.Items) > 0
}

func (d *FAQ) public(closed map[string]bool) (BlockData, bool) {
	out := *d
	out.Items = keep(d.Items, func(i FAQItem) bool { return i.Visible && !closed[i.Section] })
	return &out, len(out.Items) > 0
}
