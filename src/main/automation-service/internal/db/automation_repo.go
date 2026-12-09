package db

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Rule struct {
	ID         int64                  `json:"id"`
	ScenarioID int64                  `json:"scenario_id"`
	DeviceID   int64                  `json:"device_id"`
	Condition  map[string]interface{} `json:"condition"`
	Action     map[string]interface{} `json:"action"`
}

type AutomationRepo struct {
	pool *pgxpool.Pool
}

func NewAutomationRepo(pool *pgxpool.Pool) *AutomationRepo {
	return &AutomationRepo{pool: pool}
}

func (r *AutomationRepo) GetRulesByDevice(ctx context.Context, deviceID int64) ([]Rule, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, scenario_id, device_id, condition, action
		 FROM automation.rule WHERE device_id = $1`, deviceID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rules []Rule
	for rows.Next() {
		var rule Rule
		var condJSON, actionJSON []byte
		if err := rows.Scan(&rule.ID, &rule.ScenarioID, &rule.DeviceID, &condJSON, &actionJSON); err != nil {
			return nil, err
		}
		json.Unmarshal(condJSON, &rule.Condition)
		json.Unmarshal(actionJSON, &rule.Action)
		rules = append(rules, rule)
	}
	return rules, rows.Err()
}
