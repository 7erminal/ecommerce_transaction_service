# Legacy logging inventory

Every executable Beego/fmt log call below was removed or replaced. Locations refer to the original base commit. No runtime values are included. Request/body/response/query/SQL/error text is never retained. Errors become static operation-failure events; business events are added separately.

| Original location | Original call (source only) | Disposition |
|---|---|---|
| `api/client.go:19` | `logs.Info("Third party URL: ", fullURL)` | removed |
| `api/client.go:27` | `logs.Info("File field seen...")` | removed |
| `api/client.go:28` | `logs.Info("Key is ", key, " and value is ", value)` | removed |
| `api/client.go:31` | `logs.Error("Error accessing file:", err)` | static failure event |
| `api/client.go:33` | `logs.Info("File size:", fileInfo.Size())` | removed |
| `api/client.go:43` | `logs.Info("Interface params are nil")` | removed |
| `api/client.go:46` | `logs.Info("Interface params are not nil")` | removed |
| `controllers/callback.go:37` | `logs.Info("Received callback request: ", string(c.Ctx.Input.RequestBody))` | removed |
| `controllers/callback.go:50` | `logs.Info("Transaction callback Request data: ", string(vBytes))` | removed |
| `controllers/callback.go:55` | `logs.Info("About to get transaction by ID: ", transactionRef)` | removed |
| `controllers/callback.go:72` | `logs.Info("Request ID: ", resp.TransactionId, " found for callback processing")` | removed |
| `controllers/callback.go:76` | `logs.Info("Updating transaction status to: ", statusCode)` | removed |
| `controllers/callback.go:97` | `logs.Info("Failed to update transaction status: %v", err)` | removed |
| `controllers/callback.go:138` | `logs.Info("Payment history found: ", v)` | removed |
| `controllers/callback.go:145` | `logs.Error("Failed to update payment history: %v", err)` | static failure event |
| `controllers/callback.go:147` | `logs.Info("Payment history updated successfully for Payment ID: ", resp.TransactionId)` | removed |
| `controllers/callback.go:165` | `logs.Error("Failed to retrieve payment history: %v", err)` | static failure event |
| `controllers/callback.go:171` | `logs.Error("Failed to marshal callback request: %v", err)` | static failure event |
| `controllers/callback.go:199` | `logs.Error("Failed to create ins transaction: %v", err)` | static failure event |
| `controllers/callback.go:203` | `logs.Info("Callback response text: %s", string(resText))` | removed |
| `controllers/callback.go:204` | `logs.Info("Updating request", resp.Request.RequestId, " with callback response")` | removed |
| `controllers/callback.go:206` | `logs.Info("Found request: ", request.RequestId)` | removed |
| `controllers/callback.go:211` | `logs.Error("Failed to update request: %v", err)` | static failure event |
| `controllers/callback.go:216` | `logs.Info("Request updated successfully with callback response")` | removed |
| `controllers/callback.go:219` | `logs.Error("Failed to retrieve request by ID: %v", err)` | static failure event |
| `controllers/callback.go:250` | `logs.Info("Transaction not found for ID: %s", transactionRef)` | removed |
| `controllers/callback.go:258` | `logs.Info("Failed to retrieve transaction: %s", err.Error())` | removed |
| `controllers/callback.go:284` | `logs.Info("Received callback request: ", string(c.Ctx.Input.RequestBody))` | removed |
| `controllers/callback.go:297` | `logs.Info("Transaction callback Request data: ", string(vBytes))` | removed |
| `controllers/callback.go:302` | `logs.Info("About to get transaction by ID: ", transactionRef)` | removed |
| `controllers/callback.go:319` | `logs.Info("Request ID: ", resp.TransactionId, " found for callback processing")` | removed |
| `controllers/callback.go:323` | `logs.Info("Updating transaction status to: ", statusCode)` | removed |
| `controllers/callback.go:344` | `logs.Info("Failed to update transaction status: %v", err)` | removed |
| `controllers/callback.go:385` | `logs.Info("Payment history found: ", v)` | removed |
| `controllers/callback.go:392` | `logs.Error("Failed to update payment history: %v", err)` | static failure event |
| `controllers/callback.go:394` | `logs.Info("Payment history updated successfully for Payment ID: ", resp.TransactionId)` | removed |
| `controllers/callback.go:413` | `logs.Error("Failed to retrieve payment history: %v", err)` | static failure event |
| `controllers/callback.go:419` | `logs.Error("Failed to marshal callback request: %v", err)` | static failure event |
| `controllers/callback.go:425` | `logs.Info("Callback response text: %s", string(resText))` | removed |
| `controllers/callback.go:426` | `logs.Info("Updating request", resp.Request.RequestId, " with callback response")` | removed |
| `controllers/callback.go:428` | `logs.Info("Found request: ", request.RequestId)` | removed |
| `controllers/callback.go:433` | `logs.Error("Failed to update request: %v", err)` | static failure event |
| `controllers/callback.go:438` | `logs.Info("Request updated successfully with callback response")` | removed |
| `controllers/callback.go:441` | `logs.Error("Failed to retrieve request by ID: %v", err)` | static failure event |
| `controllers/callback.go:476` | `logs.Info("Transaction not found for ID: %s", transactionRef)` | removed |
| `controllers/callback.go:484` | `logs.Info("Failed to retrieve transaction: %s", err.Error())` | removed |
| `controllers/functions/micro_service_caller.go:38` | `logs.Info("Request to get User: ", string(reqText))` | removed |
| `controllers/functions/micro_service_caller.go:52` | `logs.Error("client.Error: %v", err)` | static failure event |
| `controllers/functions/micro_service_caller.go:65` | `logs.Info("Raw response received is ", string(read))` | removed |
| `controllers/functions/micro_service_caller.go:67` | `logs.Info("Raw response received is \n", prettyJSON.String())` | removed |
| `controllers/functions/micro_service_caller.go:78` | `logs.Info("Resp is ", data)` | removed |
| `controllers/functions/micro_service_caller.go:89` | `logs.Info("Request to get User: ", string(reqText))` | removed |
| `controllers/functions/micro_service_caller.go:103` | `logs.Error("client.Error: %v", err)` | static failure event |
| `controllers/functions/micro_service_caller.go:116` | `logs.Info("Raw response received is ", string(read))` | removed |
| `controllers/functions/micro_service_caller.go:118` | `logs.Info("Raw response received is \n", prettyJSON.String())` | removed |
| `controllers/functions/micro_service_caller.go:129` | `logs.Info("Resp is ", data)` | removed |
| `controllers/functions/micro_service_caller.go:140` | `logs.Info("Request to get Customer: ", string(reqText))` | removed |
| `controllers/functions/micro_service_caller.go:154` | `logs.Error("client.Error: %v", err)` | static failure event |
| `controllers/functions/micro_service_caller.go:167` | `logs.Info("Raw response received is ", string(read))` | removed |
| `controllers/functions/micro_service_caller.go:169` | `logs.Info("Raw response received is \n", prettyJSON.String())` | removed |
| `controllers/functions/micro_service_caller.go:180` | `logs.Info("Resp is ", data)` | removed |
| `controllers/functions/micro_service_caller.go:191` | `logs.Info("Request to get Branch: ", string(reqText))` | removed |
| `controllers/functions/micro_service_caller.go:205` | `logs.Error("client.Error: %v", err)` | static failure event |
| `controllers/functions/micro_service_caller.go:218` | `logs.Info("Raw response received is ", string(read))` | removed |
| `controllers/functions/micro_service_caller.go:220` | `logs.Info("Raw response received is \n", prettyJSON.String())` | removed |
| `controllers/functions/micro_service_caller.go:231` | `logs.Info("Resp is ", data)` | removed |
| `controllers/functions/micro_service_caller.go:242` | `logs.Info("Request to get Customer with username: ", string(reqText))` | removed |
| `controllers/functions/micro_service_caller.go:256` | `logs.Error("client.Error: %v", err)` | static failure event |
| `controllers/functions/micro_service_caller.go:269` | `logs.Info("Raw response received is ", string(read))` | removed |
| `controllers/functions/micro_service_caller.go:271` | `logs.Info("Raw response received is \n", prettyJSON.String())` | removed |
| `controllers/functions/micro_service_caller.go:282` | `logs.Info("Resp is ", data)` | removed |
| `controllers/functions/micro_service_caller.go:293` | `logs.Info("Request to update User password: ", string(reqText))` | removed |
| `controllers/functions/micro_service_caller.go:314` | `logs.Error("client.Error: %v", err)` | static failure event |
| `controllers/functions/micro_service_caller.go:327` | `logs.Info("Raw response received is ", string(read))` | removed |
| `controllers/functions/micro_service_caller.go:329` | `logs.Info("Raw response received is \n", prettyJSON.String())` | removed |
| `controllers/functions/micro_service_caller.go:340` | `logs.Info("Resp is ", data)` | removed |
| `controllers/functions/micro_service_caller.go:351` | `logs.Info("Request to get Customer: ", string(reqText))` | removed |
| `controllers/functions/micro_service_caller.go:365` | `logs.Error("client.Error: %v", err)` | static failure event |
| `controllers/functions/micro_service_caller.go:378` | `logs.Info("Raw response received is ", string(read))` | removed |
| `controllers/functions/micro_service_caller.go:380` | `logs.Info("Raw response received is \n", prettyJSON.String())` | removed |
| `controllers/functions/micro_service_caller.go:391` | `logs.Info("Resp is ", data)` | removed |
| `controllers/functions/micro_service_caller.go:402` | `logs.Info("Request to get Country: ", string(reqText))` | removed |
| `controllers/functions/micro_service_caller.go:416` | `logs.Error("client.Error: %v", err)` | static failure event |
| `controllers/functions/micro_service_caller.go:429` | `logs.Info("Raw response received is ", string(read))` | removed |
| `controllers/functions/micro_service_caller.go:431` | `logs.Info("Raw response received is \n", prettyJSON.String())` | removed |
| `controllers/functions/micro_service_caller.go:442` | `logs.Info("Resp is ", data)` | removed |
| `controllers/functions/micro_service_caller.go:453` | `logs.Info("Request to get Status: ", string(reqText))` | removed |
| `controllers/functions/micro_service_caller.go:467` | `logs.Error("client.Error: %v", err)` | static failure event |
| `controllers/functions/micro_service_caller.go:480` | `logs.Info("Raw response received is ", string(read))` | removed |
| `controllers/functions/micro_service_caller.go:482` | `logs.Info("Raw response received is \n", prettyJSON.String())` | removed |
| `controllers/functions/micro_service_caller.go:493` | `logs.Info("Resp is ", data)` | removed |
| `controllers/functions/micro_service_caller.go:504` | `logs.Info("Request to get Item: ", string(reqText))` | removed |
| `controllers/functions/micro_service_caller.go:518` | `logs.Error("client.Error: %v", err)` | static failure event |
| `controllers/functions/micro_service_caller.go:531` | `logs.Info("Raw response received is ", string(read))` | removed |
| `controllers/functions/micro_service_caller.go:533` | `logs.Info("Raw response received is \n", prettyJSON.String())` | removed |
| `controllers/functions/micro_service_caller.go:544` | `logs.Info("Resp is ", data)` | removed |
| `controllers/functions/micro_service_caller.go:555` | `logs.Info("Request to get Item: ", string(reqText))` | removed |
| `controllers/functions/micro_service_caller.go:569` | `logs.Error("client.Error: %v", err)` | static failure event |
| `controllers/functions/micro_service_caller.go:582` | `logs.Info("Raw response received is ", string(read))` | removed |
| `controllers/functions/micro_service_caller.go:584` | `logs.Info("Raw response received is \n", prettyJSON.String())` | removed |
| `controllers/functions/micro_service_caller.go:595` | `logs.Info("Resp is ", data)` | removed |
| `controllers/functions/micro_service_caller.go:606` | `logs.Info("Request to update Item quantity: ", string(reqText))` | removed |
| `controllers/functions/micro_service_caller.go:622` | `logs.Error("client.Error: %v", err)` | static failure event |
| `controllers/functions/micro_service_caller.go:635` | `logs.Info("Raw response received is ", string(read))` | removed |
| `controllers/functions/micro_service_caller.go:637` | `logs.Info("Raw response received is \n", prettyJSON.String())` | removed |
| `controllers/functions/micro_service_caller.go:648` | `logs.Info("Resp is ", data)` | removed |
| `controllers/functions/micro_service_caller.go:659` | `logs.Info("Request to get Item: ", string(reqText))` | removed |
| `controllers/functions/micro_service_caller.go:673` | `logs.Error("client.Error: %v", err)` | static failure event |
| `controllers/functions/micro_service_caller.go:686` | `logs.Info("Raw response received is ", string(read))` | removed |
| `controllers/functions/micro_service_caller.go:688` | `logs.Info("Raw response received is \n", prettyJSON.String())` | removed |
| `controllers/functions/micro_service_caller.go:699` | `logs.Info("Resp is ", data)` | removed |
| `controllers/functions/micro_service_caller.go:710` | `logs.Info("Request to get Service: ", string(reqText))` | removed |
| `controllers/functions/micro_service_caller.go:724` | `logs.Error("client.Error: %v", err)` | static failure event |
| `controllers/functions/micro_service_caller.go:737` | `logs.Info("Raw response received is ", string(read))` | removed |
| `controllers/functions/micro_service_caller.go:739` | `logs.Info("Raw response received is \n", prettyJSON.String())` | removed |
| `controllers/functions/micro_service_caller.go:750` | `logs.Info("Resp is ", data)` | removed |
| `controllers/functions/micro_service_caller.go:761` | `logs.Info("Request to get Operator: ", string(reqText))` | removed |
| `controllers/functions/micro_service_caller.go:775` | `logs.Error("client.Error: %v", err)` | static failure event |
| `controllers/functions/micro_service_caller.go:788` | `logs.Info("Raw response received is ", string(read))` | removed |
| `controllers/functions/micro_service_caller.go:790` | `logs.Info("Raw response received is \n", prettyJSON.String())` | removed |
| `controllers/functions/micro_service_caller.go:801` | `logs.Info("Resp is ", data)` | removed |
| `controllers/functions/micro_service_caller.go:810` | `logs.Info("Request to get Service")` | removed |
| `controllers/functions/micro_service_caller.go:824` | `logs.Error("client.Error: %v", err)` | static failure event |
| `controllers/functions/micro_service_caller.go:837` | `logs.Info("Raw response received is ", string(read))` | removed |
| `controllers/functions/micro_service_caller.go:839` | `logs.Info("Raw response received is \n", prettyJSON.String())` | removed |
| `controllers/functions/micro_service_caller.go:850` | `logs.Info("Resp is ", data)` | removed |
| `controllers/functions/micro_service_caller.go:859` | `logs.Info("Request to get Billers")` | removed |
| `controllers/functions/micro_service_caller.go:873` | `logs.Error("client.Error: %v", err)` | static failure event |
| `controllers/functions/micro_service_caller.go:886` | `logs.Info("Raw response received is ", string(read))` | removed |
| `controllers/functions/micro_service_caller.go:888` | `logs.Info("Raw response received is \n", prettyJSON.String())` | removed |
| `controllers/functions/micro_service_caller.go:899` | `logs.Info("Resp is ", data)` | removed |
| `controllers/functions/systemFunc.go:16` | `logs.Info("Sending user name ", customerid)` | removed |
| `controllers/functions/systemFunc.go:35` | `logs.Error("client.Error: %v", err)` | removed; safe operation events replace it |
| `controllers/functions/systemFunc.go:44` | `logs.Info("Raw response received is ", res)` | removed |
| `controllers/functions/systemFunc.go:50` | `logs.Info("Resp is ", data)` | removed |
| `controllers/functions/systemFunc.go:58` | `logs.Info("Sending item ID ", itemId)` | removed |
| `controllers/functions/systemFunc.go:82` | `logs.Error("client.Error: %v", err)` | removed; safe operation events replace it |
| `controllers/functions/systemFunc.go:88` | `logs.Error("An error occurred when reading body ", err.Error())` | removed; safe operation events replace it |
| `controllers/functions/systemFunc.go:92` | `logs.Info("Raw response received is ", res)` | removed |
| `controllers/functions/systemFunc.go:97` | `logs.Info("Resp is ", data)` | removed |
| `controllers/order_items.go:146` | `logs.Info("Order item not found: ", err.Error())` | removed |
| `controllers/order_items.go:149` | `logs.Info("Order item found: ", orderItem)` | removed |
| `controllers/order_items.go:150` | `logs.Info("Order item status: ", v.Status)` | removed |
| `controllers/order_items.go:156` | `logs.Info("Order item updated successfully: ", orderItem)` | removed |
| `controllers/order_items.go:158` | `logs.Error("An Error occurred while getting item: ", err.Error())` | static failure event |
| `controllers/order_items.go:160` | `logs.Info("Item found: ", item)` | removed |
| `controllers/order_items.go:201` | `logs.Error("An Error occurred while updating order item: ", err.Error())` | static failure event |
| `controllers/order_items.go:206` | `logs.Error("An Error occurred while updating order item: ", err.Error())` | static failure event |
| `controllers/orders.go:51` | `logs.Info("Request recieved is::: ", v)` | removed |
| `controllers/orders.go:60` | `logs.Info("Total quantity is ")` | removed |
| `controllers/orders.go:68` | `logs.Info("Currency found")` | removed |
| `controllers/orders.go:79` | `logs.Debug("About to convert ", v.OrderDate)` | removed |
| `controllers/orders.go:84` | `logs.Error("Error parsing date", error)` | static failure event |
| `controllers/orders.go:87` | `logs.Error("Date converted to time successfully", tOrderDate)` | removed (success was incorrectly logged as error) |
| `controllers/orders.go:98` | `logs.Debug("About to convert ", v.OrderEndDate)` | removed |
| `controllers/orders.go:103` | `logs.Error("Error parsing date", error)` | static failure event |
| `controllers/orders.go:106` | `logs.Error("Date converted to time successfully", tOrderDate)` | removed (success was incorrectly logged as error) |
| `controllers/orders.go:116` | `logs.Info("Customer ID is ", customerId)` | removed |
| `controllers/orders.go:119` | `logs.Error("Customer not found ", err.Error())` | static failure event |
| `controllers/orders.go:149` | `logs.Info("Order number is ", orderNumber)` | removed |
| `controllers/orders.go:152` | `logs.Error("Unable to convert order number to int")` | static failure event |
| `controllers/orders.go:158` | `logs.Info("Cart items are ", cart_items)` | removed |
| `controllers/orders.go:167` | `logs.Info("q is ", q)` | removed |
| `controllers/orders.go:168` | `logs.Info("and r is ", r.ItemId)` | removed |
| `controllers/orders.go:175` | `logs.Info("Quantity is ", each_quantity_)` | removed |
| `controllers/orders.go:184` | `logs.Error("Quantity is less ", tempQuantity)` | static failure event |
| `controllers/orders.go:208` | `logs.Info("About to add order items")` | removed |
| `controllers/orders.go:211` | `logs.Error("Error adding order item::: ", err.Error())` | static failure event |
| `controllers/orders.go:214` | `logs.Info("Performing order calculations")` | removed |
| `controllers/orders.go:217` | `logs.Error("Error upating item quantity")` | static failure event |
| `controllers/orders.go:221` | `logs.Info("Quantity is ", itemuq.Item.Quantity)` | removed |
| `controllers/orders.go:222` | `logs.Info("Item price is ", item.Item.ItemPrice)` | removed |
| `controllers/orders.go:223` | `logs.Info("Amount is ", amount_)` | removed |
| `controllers/orders.go:227` | `logs.Info("Calculations completed. Amount is ", amount_, " and quantity is ", quantity_)` | removed |
| `controllers/orders.go:234` | `logs.Error("Error adding order item. Could not find status::: ", err.Error())` | static failure event |
| `controllers/orders.go:240` | `logs.Info("Update item amount paid ", float32(item.Item.ItemPrice.ItemPrice)*float32(r.Quantity))` | removed |
| `controllers/orders.go:260` | `logs.Error("Could not find this item ", err.Error())` | static failure event |
| `controllers/orders.go:266` | `logs.Error("There was an error adding the order number ", err.Error())` | static failure event |
| `controllers/orders.go:270` | `logs.Info("Proceed state is ", proceed)` | removed |
| `controllers/orders.go:277` | `logs.Info("An error occurred when updating order")` | removed |
| `controllers/orders.go:280` | `logs.Info("About to move to transactions")` | removed |
| `controllers/orders.go:288` | `logs.Error("Error getting branch. Continue.")` | static failure event |
| `controllers/orders.go:314` | `logs.Info("About to add transaction")` | removed |
| `controllers/orders.go:316` | `logs.Info("NO error adding transaction")` | removed |
| `controllers/orders.go:382` | `fmt.Printf("custom transaction of v: %+v\n", customTxn)` | removed |
| `controllers/orders.go:391` | `logs.Error("Error thrown when adding transaction details::: ", txn_d_err.Error())` | static failure event |
| `controllers/orders.go:396` | `logs.Error("Error thrown when adding transaction::: ", txn_err.Error())` | static failure event |
| `controllers/orders.go:401` | `logs.Error("Error thrown when adding transaction::: ", err.Error())` | static failure event |
| `controllers/orders.go:406` | `logs.Error("Error thrown when adding transaction::: ", err.Error())` | static failure event |
| `controllers/orders.go:411` | `logs.Info("Message and code are ", message, " :: ", statusCode)` | removed |
| `controllers/orders.go:418` | `logs.Error("Error thrown when adding order::: ", err.Error())` | static failure event |
| `controllers/orders.go:423` | `logs.Info("Currency received is ", v.Currency)` | removed |
| `controllers/orders.go:424` | `logs.Info("Currency NOT found ", cur_err.Error())` | removed |
| `controllers/orders.go:428` | `logs.Error("Error thrown when adding order::: ", err.Error())` | static failure event |
| `controllers/orders.go:447` | `logs.Info("Transaction ID is ", v.TransactionId)` | removed |
| `controllers/orders.go:514` | `logs.Info("Order items are ", order_items)` | removed |
| `controllers/orders.go:519` | `logs.Info("Order item updated successfully")` | removed |
| `controllers/orders.go:521` | `logs.Error("Error updating order item::: ", updateOrderId.Error())` | static failure event |
| `controllers/orders.go:527` | `logs.Error("Error thrown when updating transaction::: ", err.Error())` | static failure event |
| `controllers/orders.go:537` | `logs.Error("Error thrown when updating transaction::: ", utxn_err.Error())` | static failure event |
| `controllers/orders.go:543` | `logs.Error("Error thrown when updating transaction::: ", utxn_err.Error())` | static failure event |
| `controllers/orders.go:550` | `logs.Error("Error fetching transaction::: ", txn_err.Error())` | static failure event |
| `controllers/orders.go:571` | `logs.Info("Transaction ID is ", v.TransactionId)` | removed |
| `controllers/orders.go:574` | `logs.Info("Returned date is ", txn.Order.ReturnedDate)` | removed |
| `controllers/orders.go:643` | `logs.Info("Updating return date to ", order.ReturnedDate)` | removed |
| `controllers/orders.go:645` | `logs.Error("Error updating order::: ", err.Error())` | static failure event |
| `controllers/orders.go:647` | `logs.Info("Order items are ", order)` | removed |
| `controllers/orders.go:649` | `logs.Info("Order items are ", order_items)` | removed |
| `controllers/orders.go:654` | `logs.Info("Item quantity is ", oItem.Quantity)` | removed |
| `controllers/orders.go:655` | `logs.Info("Item quantity is ", item.Quantity)` | removed |
| `controllers/orders.go:658` | `logs.Error("Error updating item::: ", err.Error())` | static failure event |
| `controllers/orders.go:661` | `logs.Error("Error thrown when updating transaction::: ", err.Error())` | static failure event |
| `controllers/orders.go:666` | `logs.Info("Item quantity updated successfully")` | removed |
| `controllers/orders.go:671` | `logs.Info("Order item updated successfully")` | removed |
| `controllers/orders.go:673` | `logs.Error("Error updating order item::: ", updateOrderId.Error())` | static failure event |
| `controllers/orders.go:679` | `logs.Error("Error thrown when updating transaction::: ", err.Error())` | static failure event |
| `controllers/orders.go:684` | `logs.Info("Order returned date is ", order.ReturnedDate)` | removed |
| `controllers/orders.go:691` | `logs.Error("Error thrown when updating transaction::: ", utxn_err.Error())` | static failure event |
| `controllers/orders.go:697` | `logs.Error("Error thrown when updating transaction::: ", utxn_err.Error())` | static failure event |
| `controllers/orders.go:704` | `logs.Error("Error fetching transaction::: ", txn_err.Error())` | static failure event |
| `controllers/orders.go:724` | `logs.Debug("Item ID to get quantity is ", orders)` | removed |
| `controllers/orders.go:778` | `logs.Debug("An error occurred getting orders ", err.Error())` | removed |
| `controllers/orders.go:798` | `logs.Error("Error fetching order by ID::: ", err.Error())` | static failure event |
| `controllers/orders.go:895` | `logs.Info("Order by ", v)` | removed |
| `controllers/orders.go:914` | `logs.Error("Error fetching all orders::: ", err.Error())` | static failure event |
| `controllers/orders.go:1109` | `logs.Error("Error fetching count of customers ... ", err.Error())` | static failure event |
| `controllers/transactions.go:71` | `logs.Error("Error converting from date:::", error.Error())` | static failure event |
| `controllers/transactions.go:75` | `logs.Error("Error converting to date:::", error2.Error())` | static failure event |
| `controllers/transactions.go:79` | `logs.Debug("Item ID to get quantity is ", transactions)` | removed |
| `controllers/transactions.go:132` | `logs.Debug("Item ID to get quantity is ", transactions)` | removed |
| `controllers/transactions.go:183` | `logs.Info("Getting transaction by ID ", id)` | removed |
| `controllers/transactions.go:197` | `fmt.Printf("Returning Order: %+v\n", v.Order)` | removed |
| `controllers/transactions.go:198` | `logs.Info("Status of the transaction si ", v.Status.Status)` | removed |
| `controllers/transactions.go:199` | `logs.Info("Branch is ", v.BranchName)` | removed |
| `controllers/transactions.go:246` | `logs.Info("Order is ", v)` | removed |
| `controllers/transactions.go:259` | `logs.Info("Query key: ", k)` | removed |
| `controllers/transactions.go:260` | `logs.Info("Query value: ", v)` | removed |
| `controllers/transactions.go:284` | `logs.Info("Error fetching Transactions ", err.Error())` | removed |
| `controllers/transactions.go:293` | `fmt.Printf("Type of transactions: %T\n", l)` | removed |
| `controllers/transactions.go:294` | `fmt.Printf("Value of transactions: %+v\n", l)` | removed |
| `controllers/transactions.go:405` | `logs.Info("About to get transaction count")` | removed |
| `controllers/transactions.go:410` | `logs.Error("Error fetching count of customers ... ", err.Error())` | static failure event |
| `main.go:16` | `logs.Error("%s", err)` | static failure event |
| `main.go:19` | `logs.SetLogger(logs.AdapterFile, `{"filename":"../logs/transaction_service.log"}`)` | removed file writer |
| `models/bil_ins_transactions.go:69` | `logs.Info("Items are: ", v)` | removed |
| `models/bil_ins_transactions.go:74` | `logs.Info("Items after trim are: ", items)` | removed |
| `models/bil_ins_transactions.go:124` | `logs.Info("ORM Fetched records: ", len(l))` | removed |
| `models/bil_ins_transactions.go:125` | `logs.Info("ORM Records: ", l)` | removed |
| `models/bil_ins_transactions.go:173` | `fmt.Println("Number of records updated in database:", num)` | removed |
| `models/bil_ins_transactions.go:188` | `fmt.Println("Number of records deleted in database:", num)` | removed |
| `models/bil_transactions.go:163` | `fmt.Println("Number of records updated in database:", num)` | removed |
| `models/bil_transactions.go:178` | `fmt.Println("Number of records deleted in database:", num)` | removed |
| `models/order_items.go:59` | `logs.Info("Order_items: ", v)` | removed |
| `models/order_items.go:148` | `fmt.Println("Number of records updated in database:", num)` | removed |
| `models/order_items.go:163` | `fmt.Println("Number of records deleted in database:", num)` | removed |
| `models/orders.go:192` | `fmt.Println("Number of records updated in database:", num)` | removed |
| `models/orders.go:207` | `fmt.Println("Number of records deleted in database:", num)` | removed |
| `models/request.go:153` | `fmt.Println("Number of records updated in database:", num)` | removed |
| `models/request.go:168` | `fmt.Println("Number of records deleted in database:", num)` | removed |
| `models/status.go:139` | `fmt.Println("Number of records updated in database:", num)` | removed |
| `models/status.go:154` | `fmt.Println("Number of records deleted in database:", num)` | removed |
| `models/status_codes.go:139` | `fmt.Println("Number of records updated in database:", num)` | removed |
| `models/status_codes.go:154` | `fmt.Println("Number of records deleted in database:", num)` | removed |
| `models/transaction_details.go:148` | `fmt.Println("Number of records updated in database:", num)` | removed |
| `models/transaction_details.go:163` | `fmt.Println("Number of records deleted in database:", num)` | removed |
| `models/transactions.go:66` | `logs.Info("About to get transaction details...")` | removed |
| `models/transactions.go:72` | `logs.Info("No error. Continue to loop through orders ", v.Order)` | removed |
| `models/transactions.go:74` | `logs.Error("Error loading related..", err.Error())` | static failure event |
| `models/transactions.go:79` | `fmt.Printf("Order details are: %+v\n", v.Order.OrderDetails)` | removed |
| `models/transactions.go:130` | `logs.Info("Getting all transactions")` | removed |
| `models/transactions.go:140` | `logs.Info("Adding or statement")` | removed |
| `models/transactions.go:147` | `logs.Info("Condition set ", qs)` | removed |
| `models/transactions.go:154` | `logs.Info("Modified query is ", k, " and ", v)` | removed |
| `models/transactions.go:203` | `logs.Info("Data fetched ", qs)` | removed |
| `models/transactions.go:204` | `fmt.Printf("Type of v: %T\n", qs)` | removed |
| `models/transactions.go:205` | `fmt.Printf("Value of v: %+v\n", qs)` | removed |
| `models/transactions.go:207` | `logs.Info("Data fetched for txns ", l)` | removed |
| `models/transactions.go:209` | `fmt.Printf("Value of this guy: %+v\n", v)` | removed |
| `models/transactions.go:212` | `logs.Info("Order ID is ", v.Order.OrderId)` | removed |
| `models/transactions.go:214` | `logs.Info("Error is nil. Proceeding with ")` | removed |
| `models/transactions.go:215` | `fmt.Printf("Value of order: %+v\n", v.Order)` | removed |
| `models/transactions.go:220` | `logs.Info("No error. Continue to loop through orders ", v.Order)` | removed |
| `models/transactions.go:222` | `logs.Error("Error loading related..", err.Error())` | static failure event |
| `models/transactions.go:229` | `logs.Info("Data fetched for txns 2 ", l)` | removed |
| `models/transactions.go:231` | `fmt.Printf("Value of vv: %+v\n", v)` | removed |
| `models/transactions.go:236` | `logs.Info("Error is not nil. Proceeding")` | removed |
| `models/transactions.go:240` | `logs.Info("Each order detail is ", order)` | removed |
| `models/transactions.go:244` | `logs.Error("Error reading transaction related. ", err.Error())` | static failure event |
| `models/transactions.go:267` | `fmt.Println("Number of records updated in database:", num)` | removed |
| `models/transactions.go:282` | `fmt.Println("Number of records deleted in database:", num)` | removed |
| `models/transactions.go:301` | `logs.Info("Adding or statement")` | removed |
| `models/transactions.go:308` | `logs.Info("Condition set ", qs)` | removed |
| `models/transactions.go:320` | `logs.Info("Modified query is ", k, " and ", v)` | removed |
| `models/transactions.go:324` | `logs.Info("Count of transactions is ", c)` | removed |
| `models/user_ins_transactions.go:68` | `logs.Info("Items are: ", v)` | removed |
| `models/user_ins_transactions.go:73` | `logs.Info("Items after trim are: ", items)` | removed |
| `models/user_ins_transactions.go:123` | `logs.Info("ORM Fetched records: ", len(l))` | removed |
| `models/user_ins_transactions.go:124` | `logs.Info("ORM Records: ", l)` | removed |
| `models/user_ins_transactions.go:154` | `fmt.Println("Number of records updated in database:", num)` | removed |
| `models/user_ins_transactions.go:195` | `fmt.Println("Number of records deleted in database:", num)` | removed |
| `models/user_request.go:153` | `fmt.Println("Number of records updated in database:", num)` | removed |
| `models/user_request.go:168` | `fmt.Println("Number of records deleted in database:", num)` | removed |
| `models/user_transactions.go:153` | `fmt.Println("Number of records updated in database:", num)` | removed |
| `models/user_transactions.go:196` | `fmt.Println("Number of records deleted in database:", num)` | removed |

## Non-call diagnostic sources disabled or intercepted

- `main.go`: `orm.Debug = true` becomes false; no SQL/parameter dumps.
- `api/client.go`: `beegoRequest.Debug(true)` becomes false; no request dumps.
- ORM `DebugLog` (also used for connection errors independently of Debug) is
  routed to `io.Discard`. The application logs a fixed DB-registration failure.
- MySQL's independent stderr logger becomes a static JSON event logger.
- Beego built-in access logging is disabled; Beego debug logging is suppressed
  to disable its separate dev-mode access line. Application slog DEBUG remains
  available. Beego free-form messages/arguments are replaced with the fixed
  `framework_log` event through the slog adapter, never interpolated.
- Standard-library logging is routed to a fixed `runtime_log` JSON event,
  never free-form text.

## Remaining non-migrated application log calls

None in the runtime application. No executable `logs.Info/Error/...` or
`fmt.Print*` calls remain outside the adapter/tests and immutable upstream copy.
Static failure events deliberately omit error strings, queries, response DTOs
and provider messages, even at DEBUG level. Order/transaction mutation events
add validated business IDs and outcome; callback receipt events add validated
provider reference and transaction ID. Beego/standard/driver events lacking a
request context have all required fields with empty correlation values, not a
racy process-global "current request".

Generated Swagger content and historical migration programs were not converted
into runtime logs. The frozen shared trace module remains byte-identical.
