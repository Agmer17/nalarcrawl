package news

import (
	"github.com/Agmer17/nalarcrawl/source"
)

func All() []source.NewsSource {
	return []source.NewsSource{
		NewKompas(),
	}
}
