package db

// activityUserOutputExpr selects the user joined with activityUserJoinExpr as a types.ActivityUser, or NULL when
// there is none. A service account's backing user has no membership, so its join selects the name with the
// membership fields NULL and not deleted.
const activityUserOutputExpr = `
	CASE WHEN u.id IS NOT NULL THEN (
		u.name,
		u.image_id,
		CASE WHEN sa.id IS NULL THEN j.customer_organization_id END,
		CASE WHEN sa.id IS NULL THEN j.partner_organization_id END,
		CASE WHEN sa.id IS NOT NULL THEN false ELSE j.user_account_id IS NULL END
	) END`

// activityUserJoinExpr joins the user userIDExpr selects and their membership in the vendor's organization, which
// orgIDExpr has to select.
func activityUserJoinExpr(userIDExpr, orgIDExpr string) string {
	return `
		LEFT JOIN UserAccount u ON u.id = ` + userIDExpr + `
		LEFT JOIN ServiceAccount sa ON sa.user_account_id = u.id
		LEFT JOIN Organization_UserAccount j ON j.user_account_id = u.id AND j.organization_id = ` + orgIDExpr
}
