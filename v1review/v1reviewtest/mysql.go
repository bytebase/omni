package v1reviewtest

import "github.com/bytebase/omni/metadata"

// MySQLDatabase returns the schema Bytebase reviews MySQL-family corpora
// against: database "test" holding tables tech_book and orders.
func MySQLDatabase() *metadata.DatabaseSchemaMetadata {
	return &metadata.DatabaseSchemaMetadata{
		Name: "test",
		Schemas: []*metadata.SchemaMetadata{
			{
				Tables: []*metadata.TableMetadata{
					{
						Name: "tech_book",
						Columns: []*metadata.ColumnMetadata{
							{
								Name: "id",
								Type: "int",
							},
							{
								Name: "name",
								Type: "varchar(255)",
							},
							{
								Name: "creator",
								Type: "varchar(255)",
							},
						},
						Indexes: []*metadata.IndexMetadata{
							{
								Name:        "PRIMARY",
								Expressions: []string{"id", "name"},
								Unique:      true,
								Primary:     true,
							},
							{
								Name:        "old_uk",
								Expressions: []string{"id", "name"},
								Unique:      true,
							},
							{
								Name:        "old_index",
								Expressions: []string{"id", "name"},
							},
						},
					},
					{
						Name: "orders",
						Columns: []*metadata.ColumnMetadata{
							{Name: "order_id", Type: "int"},
							{Name: "customer_name", Type: "varchar(255)"},
							{Name: "amount", Type: "decimal(10,2)"},
							{Name: "note", Type: "varchar(255)"},
							// name also exists here (non-indexed) so tests can verify
							// qualified lookups distinguish tech_book.name (indexed) from orders.name.
							{Name: "name", Type: "varchar(255)"},
						},
						Indexes: []*metadata.IndexMetadata{
							{
								Name:        "PRIMARY",
								Expressions: []string{"order_id"},
								Unique:      true,
								Primary:     true,
							},
							{
								Name:        "idx_customer",
								Expressions: []string{"customer_name"},
							},
							{
								Name:        "idx_amount",
								Expressions: []string{"amount"},
							},
						},
					},
				},
			},
		},
	}
}
