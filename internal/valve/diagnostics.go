package valve

type Diagnostics struct {
	openCycles  int
	closeCycles int
	timeouts    int
}

func (d *Diagnostics) RecordOpen() {
	d.openCycles++
}

func (d *Diagnostics) RecordClose() {
	d.closeCycles++
}

func (d *Diagnostics) RecordTimeout() {
	d.timeouts++
}

func (d *Diagnostics) OpenCycles() int {
	return d.openCycles
}



func (d *Diagnostics) Timeouts() int {
	return d.timeouts
}
