package messages

import "regexp"

// snowflakeRe matches Discord snowflake IDs: 17–20 decimal digits.
var snowflakeRe = regexp.MustCompile(`^[0-9]{17,20}$`)

// IsSnowflake reports whether s looks like a Discord snowflake ID (17–20 decimal digits).
func IsSnowflake(s string) bool {
	return snowflakeRe.MatchString(s)
}
