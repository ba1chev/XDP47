package scheduler

import (
    "context"
    "fmt"
    "log"
    "time"

    xdb "github.com/example/xdp47/internal/db"
)

// Options defines scheduling behaviour for a rollout. Fields correspond to
// configurable knobs controlling timing, gating and health checks. Zero
// values for MinSuccessRatio and MaxFailuresPerWave disable those checks.
// When AbortOnZeroEligible is true, waves with no eligible devices cause
// the rollout to abort.
type Options struct {
    WaveInterval       time.Duration
    HeartbeatGrace     time.Duration
    RequireOK          bool
    SkipOffline        bool
    MinSuccessRatio    float64
    MaxFailuresPerWave int
    AbortOnZeroEligible bool
}


func StartRollout(ctx context.Context, store *xdb.Store, rollout xdb.Rollout, opt Options) error {
    if store == nil || !store.Enabled {
        return fmt.Errorf("scheduler requires db store")
    }
    devs, err := store.FilterDevicesBySelector(ctx, rollout.Tenant, rollout.Selector)
    if err != nil {
        return err
    }
    if len(devs) == 0 {
        log.Printf("[sched] rollout %s: no matching devices", rollout.ID)
        _ = store.UpdateRolloutStatus(ctx, rollout.ID, "failed")
        return nil
    }
    waves := rollout.Waves
    if waves <= 0 {
        waves = 1
    }

    
    buckets := make([][]string, waves)
    for i, d := range devs {
        buckets[i%waves] = append(buckets[i%waves], d.ID)
    }
    if err := store.UpdateRolloutStatus(ctx, rollout.ID, "running"); err != nil {
        return err
    }

    for wi := 0; wi < waves; wi++ {
        select {
        case <-ctx.Done():
            // rollout aborted; update status before exiting
            if store != nil && store.Enabled {
                _ = store.UpdateRolloutStatus(context.Background(), rollout.ID, "aborted")
            }
            return ctx.Err()
        default:
        }
        waveID := fmt.Sprintf("run-%s-%d", rollout.ID, wi+1)
        now := time.Now().UTC()
        _ = store.InsertRolloutRun(ctx, waveID, rollout.ID, wi+1, buckets[wi], "running", &now)

        successes := 0
        failures := 0
        eligible := 0

        for _, id := range buckets[wi] {
            // find device info from devs slice
            var dv *xdb.Device
            for i := range devs {
                if devs[i].ID == id {
                    dv = &devs[i]
                    break
                }
            }
            if dv == nil {
                continue
            }
            offline := dv.LastSeen.IsZero() || time.Since(dv.LastSeen) > opt.HeartbeatGrace
            badStatus := opt.RequireOK && dv.Status != "ok"

            if offline {
                if opt.SkipOffline {
                    // skipped devices are not counted as eligible when skip flag is set
                    log.Printf("[sched] rollout %s wave %d: device %s SKIPPED (offline)", rollout.ID, wi+1, id)
                    continue
                }
                // offline device counts as failure and eligible
                failures++
                eligible++
                log.Printf("[sched] rollout %s wave %d: device %s FAILED (offline)", rollout.ID, wi+1, id)
                continue
            }
            if badStatus {
                failures++
                eligible++
                log.Printf("[sched] rollout %s wave %d: device %s FAILED (status=%s)", rollout.ID, wi+1, id, dv.Status)
                continue
            }

            // attempt to apply deployment
            if err := store.ApplyVersionChannel(ctx, dv.ID, rollout.Artifact, rollout.Channel); err != nil {
                failures++
                eligible++
                log.Printf("[sched] rollout %s wave %d: device %s APPLY ERROR: %v", rollout.ID, wi+1, dv.ID, err)
                continue
            }
            successes++
            eligible++
            log.Printf("[sched] rollout %s wave %d: device %s APPLY OK (version=%s, channel=%s)",
                rollout.ID, wi+1, dv.ID, rollout.Artifact, rollout.Channel)
        }

        // If no eligible devices and AbortOnZeroEligible is set, abort rollout.
        if eligible == 0 {
            if opt.AbortOnZeroEligible {
                log.Printf("[sched] rollout %s wave %d: no eligible devices; aborting rollout", rollout.ID, wi+1)
                _ = store.CompleteRolloutRun(ctx, waveID, "failed", time.Now().UTC())
                _ = store.UpdateRolloutStatus(ctx, rollout.ID, "failed")
                return nil
            }
            // otherwise treat as successful completion of this wave but nothing was done
            _ = store.CompleteRolloutRun(ctx, waveID, "completed", time.Now().UTC())
        } else {
            // Evaluate gating conditions
            successRatio := float64(successes) / float64(eligible)
            failLimitBreached := opt.MaxFailuresPerWave > 0 && failures > opt.MaxFailuresPerWave
            ratioBreached := opt.MinSuccessRatio > 0 && successRatio < opt.MinSuccessRatio
            if failLimitBreached || ratioBreached {
                // gating violated: mark wave failed and abort rollout
                log.Printf("[sched] rollout %s wave %d: gating breached (successRatio=%.2f, failures=%d)", rollout.ID, wi+1, successRatio, failures)
                _ = store.CompleteRolloutRun(ctx, waveID, "failed", time.Now().UTC())
                _ = store.UpdateRolloutStatus(ctx, rollout.ID, "failed")
                return nil
            }
            // Determine status for this wave: partial vs completed
            if failures > 0 {
                _ = store.CompleteRolloutRun(ctx, waveID, "partial", time.Now().UTC())
            } else {
                _ = store.CompleteRolloutRun(ctx, waveID, "completed", time.Now().UTC())
            }
        }

        if wi < waves-1 {
            select {
            case <-ctx.Done():
                // rollout aborted; update status and exit
                if store != nil && store.Enabled {
                    _ = store.UpdateRolloutStatus(context.Background(), rollout.ID, "aborted")
                }
                return ctx.Err()
            case <-time.After(opt.WaveInterval):
            }
        }
    }
    // all waves executed; mark rollout completed
    _ = store.UpdateRolloutStatus(ctx, rollout.ID, "completed")
    return nil
}