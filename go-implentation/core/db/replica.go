package db

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// KillSwitchSession is the part of the session ReplicaKillSwitch uses (*session.Session).
type KillSwitchSession interface {
	Has(key string) bool
	Get(key string, v any) bool
	Set(key string, v any) error
	Remove(key string)
}

// RequestTimer is the datetime.time service's getRequestTime().
type RequestTimer interface {
	RequestTime() int64
}

// SettingsGetter is Settings::get().
type SettingsGetter interface {
	Get(name string, def any) any
}

// ReplicaKillSwitch is Drupal\Core\Database\ReplicaKillSwitch: it stops a session from
// reading replicas for a while after a write.
type ReplicaKillSwitch struct {
	Settings SettingsGetter
	Time     RequestTimer
	Session  KillSwitchSession
	Database *Database
}

// ignoreReplicaServer is the session key holding the time until which replicas are
// ignored.
const ignoreReplicaServer = "ignore_replica_server"

// CheckReplicaServer is checkReplicaServer(), run on each request: replicas of the
// default connection are ignored until the session's time has passed.
func (k *ReplicaKillSwitch) CheckReplicaServer(ctx context.Context) {
	if !k.Session.Has(ignoreReplicaServer) {
		return
	}
	var until int64
	k.Session.Get(ignoreReplicaServer, &until)
	if until >= k.Time.RequestTime() {
		k.Database.IgnoreTarget("default", "replica")
	} else {
		k.Session.Remove(ignoreReplicaServer)
	}
}

// Trigger is trigger(): when the default connection has replicas, the session ignores
// them for maximum_replication_lag seconds (300 by default).
func (k *ReplicaKillSwitch) Trigger() error {
	info := k.Database.GetConnectionInfo("default")
	if info == nil || info.Len() <= 1 {
		return nil
	}
	duration := phparray.ToInt(k.Settings.Get("maximum_replication_lag", int64(300)))
	return k.Session.Set(ignoreReplicaServer, k.Time.RequestTime()+duration)
}
