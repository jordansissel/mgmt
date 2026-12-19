// Mgmt
// Copyright (C) James Shubin and the project contributors
// Written by James Shubin <james@shubin.ca> and the project contributors
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.
//
// Additional permission under GNU GPL version 3 section 7
//
// If you modify this program, or any covered work, by linking or combining it
// with embedded mcl code and modules (and that the embedded mcl code and
// modules which link with this program, contain a copy of their source code in
// the authoritative form) containing parts covered by the terms of any other
// license, the licensors of this program grant you additional permission to
// convey the resulting work. Furthermore, the licensors of this program grant
// the original author, James Shubin, additional permission to update this
// additional permission if he deems it necessary to achieve the goals of this
// additional permission.

package resources

import (
	"context"
	"fmt"

	"github.com/foxboron/go-uefi/efi/attributes"
	"github.com/purpleidea/mgmt/engine"
	"github.com/purpleidea/mgmt/engine/traits"
	"github.com/purpleidea/mgmt/util/recwatch"
)

func init() {
	// XXX: Make 'efiboot' a const
	engine.RegisterResource("efiboot:entry", func() engine.Res { return &EfibootEntryRes{} })
}

// XXX: autoedges?
// Probably? Boot order changes should happen *after* any boot entries.
// var _ engine.EdgeableRes = &EfibootEntryRes{} // compile time check

type EfibootEntryRes struct {
	traits.Base
	traits.Edgeable
	// XXX: Groupable?
	//traits.Groupable // can be grouped into HTTPServerRes

	init *engine.Init

	// Path is the local file path to use with this boot entry.
	// The file must be a valid EFI executable.
	//
	// This param cannot be used if 'interface' is set.
	Path string `lang:"path" yaml:"path"`

	// Interface is the network interface to use when netbooting.
	//
	// This param cannot be used if 'path' is set.
	Interface string `lang:"interface" yaml:"interface"`

	// Bootnext, if true, will configure UEFI to use this boot entry on the next boot.
	// Per the UEFI specification, this is used exactly once on the next boot and then deleted immediately.
	//
	// > After the BootNext boot option is tried the normal BootOrder list is used.
	// > To prevent loops, the boot manager deletes this variable before
	// > transferring control to the preselected boot option.
	Bootnext bool `lang:"bootnext" yaml:"bootnext"`

	// State must be 'exists' or 'absent'.
	State string `lang:"state" yaml:"state"`
}

// Init implements [engine.Res].
func (obj *EfibootEntryRes) Init(init *engine.Init) error {
	obj.init = init // save for later

	return nil
}

// Validate implements [engine.Res].
func (obj *EfibootEntryRes) Validate() error {
	if obj.State != "absent" && obj.State != "exists" {
		return fmt.Errorf("state must be 'absent' or 'exists'")
	}

	if obj.Interface == "" && obj.Path == "" {
		return fmt.Errorf("either interface or path must be set")
	}

	if obj.Interface != "" && obj.Path != "" {
		return fmt.Errorf("only one of interface or path may be set")
	}

	return nil
}

// CheckApply implements [engine.Res].
func (obj *EfibootEntryRes) CheckApply(ctx context.Context, apply bool) (checkOK bool, err error) {
	checkOK = true
	err = nil
	obj.init.Logf("efiboot:entry CheckApply(%b)", apply)

	return
}

// Cleanup implements [engine.Res].
func (obj *EfibootEntryRes) Cleanup() error {
	return nil
}

// Cmp implements [engine.Res].
func (obj *EfibootEntryRes) Cmp(r engine.Res) error {
	res, ok := r.(*EfibootEntryRes)
	if !ok {
		return fmt.Errorf("res is not the same kind")
	}

	if obj.State != res.State {
		return fmt.Errorf("state differs: %s vs %s", obj.State, res.State)
	}
	if obj.Interface != res.Interface {
		return fmt.Errorf("interface differs: %s vs %s", obj.Interface, res.Interface)
	}
	if obj.Path != res.Path {
		return fmt.Errorf("path differs: %s vs %s", obj.Path, res.Path)
	}
	if obj.Bootnext != res.Bootnext {
		return fmt.Errorf("bootnext differs: %t vs %t", obj.Bootnext, res.Bootnext)
	}

	return nil
}

// Watch implements [engine.Res].
func (obj *EfibootEntryRes) Watch(ctx context.Context) (err error) {
	efivarWatcher, err := recwatch.NewRecWatcher(ctx, attributes.Efivars, true)
	if err != nil {
		return
	}
	defer efivarWatcher.Cleanup()

	if err := obj.init.Event(ctx); err != nil {
		return err
	}

	for {
		var event *recwatch.Event
		var ok bool

		if err := ctx.Err(); err != nil {
			return err // engine is shutting us down
		}

		select {
			case <-ctx.Done(): // unblock
				return ctx.Err()
			case event, ok = <-efivarWatcher.Events():
				// empty, fall through below...
		}

		if !ok {
			return fmt.Errorf("efivar watcher channel shutdown")
		}

		if event == nil {
			return fmt.Errorf("bug: unexpected nil recwatch event")
		}

		if event.Error != nil {
			return event.Error
		}

		err = obj.init.Event(ctx)
		if err != nil {
			return err
		}
	}
}

// Default returns some sensible defaults for this resource.
func (obj *EfibootEntryRes) Default() engine.Res {
	return &EfibootEntryRes{
		State:    "exists",
		Bootnext: false,
	}
}
