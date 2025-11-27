- [done ] change menu_dal -all endpoints work correctly (just need to fix error messages in service)
- [done ] cahnge inventory_dal -all endpoints work correctly (just need to fix error messages in service)
- [done ] cahnge order_dal -all endpoints work correctly (just need to fix error messages in service)

- [ ] use Arrays in sql somewhere(odk where)

### new endpoints
- [ ] GET /orders/numberOfOrderedItems?startDate={startDate}&endDate={endDate}
Returns a list of ordered items and their quantities for a specified time period. If the startDate and endDate parameters are not provided, the endpoint should return data for the entire time span.

Parameters:
startDate (optional): The start date of the period in YYYY-MM-DD format.
endDate (optional): The end date of the period in YYYY-MM-DD format.
Response example:

``` 
GET /numberOfOrderedItems?startDate=10.11.2024&endDate=11.11.2024
HTTP/1.1 200 OK
Content-Type: application/json

{
  "latte": 109,
  "muffin": 56,
  "espresso": 120,
  "raff": 0,
  ...
}
```
- [ ] GET /reports/search
Search through orders, menu items, and customers with partial matching and ranking.

Parameters:
q (required): Search query string
filter (optional): What to search through, can be multiple values comma-separated:
orders (search in customer names and order details)
menu (search in item names and descriptions)
all (default, search everywhere)
minPrice (optional): Minimum order/item price to include
maxPrice (optional): Maximum order/item price to include

- [ ] GET /inventory/getLeftOvers?sortBy={value}&page={page}&pageSize={pageSize}
Returns the inventory leftovers in the coffee shop, including sorting and pagination options.

Parameters:
sortBy (optional): Determines the sorting method. Can be either:
price: Sort by item price.
quantity: Sort by item quantity.
page (optional): Current page number, starting from 1.
pageSize (optional): Number of items per page. Default value: 10.
Response:
Includes:
A list of leftovers sorted and paginated.
currentPage: The current page number.
hasNextPage: Boolean indicating whether there is a next page.
totalPages: Total number of pages.

- [ ] POST /orders/batch-process
 Process multiple orders simultaneously while ensuring inventory consistency. This endpoint must handle concurrent orders and maintain data integrity using transactions.

