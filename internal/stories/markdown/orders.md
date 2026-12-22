# Orders API

Ask for a shop's orders, or place one. Every request needs a **key**, sent in
the `Authorization` header, and *every* answer is JSON.  
Keys are on the [settings page](/shop/settings "Your shop's settings").

## List orders

`GET /shop/orders` answers the newest orders first.

| Field      | Meaning                          | Required |   Example |
|:-----------|:---------------------------------|:--------:|----------:|
| `status`   | `open` or `sent`                 |    no    |      open |
| `placed`   | the day, as `2026-12-22`         |    no    | 2026\-12\-22 |
| `size`     | how many, at most **100**        |    no    |        25 |

```json
{
  "orders": [{"id": 1001, "toy": "Wooden train", "total": "25.00", "note": "<b>Gift</b> wrapped, and please leave it at the door"}]
}
```

### When it fails

1. Read the `code` in the answer.
2. Act on it:
   - `401`: the key is wrong
   - `429`: wait, then ask again
3. Still stuck? Write to <api@shop.example>.

#### Asking again

An order placed twice with one key is one order.

    curl -X POST https://shop.example/shop/orders

> A key is a password.
>
> - Never put it in a page.
> - Never send it by e-mail.

***

##### Not shown as a picture

![The states an order goes through](/shop/orders/states.png)

###### HTML is text

Write <b>bold</b> as two stars. A [link that runs script](javascript:alert(1))
is only its words, and so is one to [a section](#list-orders).

<table>
  <tr><td>as typed</td></tr>
</table>
