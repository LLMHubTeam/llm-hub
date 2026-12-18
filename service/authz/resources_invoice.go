package authz

// Invoice review permissions. -- LLM Hub

const (
	ResourceInvoice = "invoice"

	ActionManage = "manage"
)

var (
	InvoiceRead   = Permission{Resource: ResourceInvoice, Action: ActionRead}
	InvoiceManage = Permission{Resource: ResourceInvoice, Action: ActionManage}
)

func init() {
	RegisterResource(ResourceDefinition{
		Resource: ResourceInvoice,
		LabelKey: "Invoices",
		Actions: []ActionDefinition{
			{
				Action:         ActionRead,
				LabelKey:       "View invoice requests",
				DescriptionKey: "View invoice requests, buyer titles and their certificates, and export invoice requests.",
				DefaultRoles:   []string{BuiltInRoleAdmin},
			},
			{
				Action:         ActionManage,
				LabelKey:       "Handle invoice requests",
				DescriptionKey: "Verify or reject invoice titles, and mark invoice requests as issued, rejected or voided.",
				DefaultRoles:   []string{BuiltInRoleAdmin},
			},
		},
	})
}
