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
				DescriptionKey: "View and export invoice requests, including the buyer's certificate.",
				DefaultRoles:   []string{BuiltInRoleAdmin},
			},
			{
				Action:         ActionManage,
				LabelKey:       "Handle invoice requests",
				DescriptionKey: "Mark invoice requests as issued, rejected or voided.",
				DefaultRoles:   []string{BuiltInRoleAdmin},
			},
		},
	})
}
