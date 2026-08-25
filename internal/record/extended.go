package record

import "os"

func (j *Journal) Open() error {
	return os.MkdirAll(j.dir, 0755)
}

func (e Entry) String() string {
	return e.render()
}
