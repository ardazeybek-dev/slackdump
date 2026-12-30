// Copyright (c) 2021-2026 Rustam Gilyazov and Contributors.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package format

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_detectAndRead(t *testing.T) {
	tests := []struct {
		name    string
		json    string
		want    dumptype
		wantErr error
	}{
		{"conversation", `{"channel_id": "C1", "messages": []}`, dtConversation, nil},
		{"channels", `[{"id": "C1", "name": "general", "creator": "U1"}]`, dtChannels, nil},
		{"channels, the first one is a direct message", `[{"id": "D1", "is_im": true, "user": "U1"}, {"id": "C1", "name": "general", "creator": "U1"}]`, dtChannels, nil},
		{"only direct messages", `[{"id": "D1", "is_im": true, "user": "U1"}]`, dtChannels, nil},
		{"channel without a creator", `[{"id": "C1", "name": "general", "is_channel": true}]`, dtChannels, nil},
		{"users", `[{"id": "U1", "name": "bob", "real_name": "Bob"}]`, dtUsers, nil},
		{"users, the first one has no real name", `[{"id": "U1", "name": "bot"}, {"id": "U2", "name": "bob", "real_name": "Bob"}]`, dtUsers, nil},
		{"empty list", `[]`, dtUnknown, ErrUnknown},
		{"list of something else", `[{"id": "X1"}]`, dtUnknown, ErrUnknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := detectAndRead(strings.NewReader(tt.json))
			assert.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, got.filetype)
		})
	}
}
