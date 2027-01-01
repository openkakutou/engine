package statemachine

import "github.com/openkakutou/engine/v2/evaluator"

// spawnsOf are the Projectile controllers the fighter ran, in order, without the changes between them.
func spawnsOf(ctx *evaluator.Context) []evaluator.ProjectileSpawn {
	var spawns []evaluator.ProjectileSpawn
	for _, op := range ctx.ProjectileOps {
		if !op.Changes {
			spawns = append(spawns, op.Spawn)
		}
	}
	return spawns
}
