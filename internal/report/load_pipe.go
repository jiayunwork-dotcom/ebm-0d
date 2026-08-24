package report

type loadPipe struct {
	open bool
	tags map[int]string
}

func newLoadPipe() *loadPipe {
	return &loadPipe{open: true, tags: make(map[int]string, 4)}
}

func (p *loadPipe) Close() {
	p.open = false
	p.tags = nil
}

func (p *loadPipe) tag(i int, v string) {
	p.tags[i] = v
}

func sealLoadPipe(name string) {
	p := newLoadPipe()
	p.Close()
	p.tag(0, name)
}
