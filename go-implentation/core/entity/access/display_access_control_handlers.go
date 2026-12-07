package access

import (
	"context"
	"fmt"

	coreaccess "github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// Class names.
const (
	ClassEntityFormDisplayAccessControlHandler = `Drupal\Core\Entity\Entity\Access\EntityFormDisplayAccessControlHandler`
	ClassEntityViewDisplayAccessControlHandler = `Drupal\Core\Entity\Entity\Access\EntityViewDisplayAccessControlHandler`
)

func init() {
	entity.RegisterClass(entity.Class{Name: ClassEntityFormDisplayAccessControlHandler, Parent: entity.ClassEntityAccessControlHandler,
		Handler: func(_ *entity.Services, et entity.EntityTypeInterface) (any, error) {
			if et == nil {
				return nil, entity.Errorf(entity.ErrInvalidArgument, "EntityFormDisplayAccessControlHandler needs an entity type")
			}
			return NewEntityFormDisplayAccessControlHandler(et), nil
		}})
	entity.RegisterClass(entity.Class{Name: ClassEntityViewDisplayAccessControlHandler, Parent: entity.ClassEntityAccessControlHandler,
		Handler: func(_ *entity.Services, et entity.EntityTypeInterface) (any, error) {
			if et == nil {
				return nil, entity.Errorf(entity.ErrInvalidArgument, "EntityViewDisplayAccessControlHandler needs an entity type")
			}
			return NewEntityViewDisplayAccessControlHandler(et), nil
		}})
}

// targetEntityTyped is the part of EntityDisplayInterface the handlers read
// (*display.EntityDisplayBase implements it).
type targetEntityTyped interface {
	TargetEntityTypeID() string
}

// EntityFormDisplayAccessControlHandler is
// Drupal\Core\Entity\Entity\Access\EntityFormDisplayAccessControlHandler.
type EntityFormDisplayAccessControlHandler struct {
	*entity.EntityAccessControlHandler
}

// NewEntityFormDisplayAccessControlHandler is new
// EntityFormDisplayAccessControlHandler($entity_type).
func NewEntityFormDisplayAccessControlHandler(entityType entity.EntityTypeInterface) *EntityFormDisplayAccessControlHandler {
	h := &EntityFormDisplayAccessControlHandler{entity.NewEntityAccessControlHandler(entityType)}
	h.SetThis(h)
	return h
}

// CheckAccess is checkAccess(): the parent's result, or the "administer <type> form
// display" permission.
func (h *EntityFormDisplayAccessControlHandler) CheckAccess(ctx context.Context, e entity.EntityInterface, operation string, account sdk.Account) (coreaccess.Result, error) {
	return displayCheckAccess(ctx, h.EntityAccessControlHandler, e, operation, account, "administer %s form display")
}

// EntityViewDisplayAccessControlHandler is
// Drupal\Core\Entity\Entity\Access\EntityViewDisplayAccessControlHandler.
type EntityViewDisplayAccessControlHandler struct {
	*entity.EntityAccessControlHandler
}

// NewEntityViewDisplayAccessControlHandler is new
// EntityViewDisplayAccessControlHandler($entity_type).
func NewEntityViewDisplayAccessControlHandler(entityType entity.EntityTypeInterface) *EntityViewDisplayAccessControlHandler {
	h := &EntityViewDisplayAccessControlHandler{entity.NewEntityAccessControlHandler(entityType)}
	h.SetThis(h)
	return h
}

// CheckAccess is checkAccess(): the parent's result, or the "administer <type> display"
// permission.
func (h *EntityViewDisplayAccessControlHandler) CheckAccess(ctx context.Context, e entity.EntityInterface, operation string, account sdk.Account) (coreaccess.Result, error) {
	return displayCheckAccess(ctx, h.EntityAccessControlHandler, e, operation, account, "administer %s display")
}

func displayCheckAccess(ctx context.Context, parent *entity.EntityAccessControlHandler, e entity.EntityInterface, operation string, account sdk.Account, permission string) (coreaccess.Result, error) {
	d, ok := e.(targetEntityTyped)
	if !ok {
		return nil, entity.Errorf(entity.ErrInvalidArgument, "%T is not an entity display", e)
	}
	r, err := parent.CheckAccess(ctx, e, operation, account)
	if err != nil {
		return nil, err
	}
	return r.OrIf(coreaccess.AllowedIfHasPermission(account, fmt.Sprintf(permission, d.TargetEntityTypeID()))), nil
}
