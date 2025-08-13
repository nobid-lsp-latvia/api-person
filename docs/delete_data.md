# Update Persons data

## Request

```bash
DELETE {host}/1.0/
```

### Authorization

`bearer` token

### Body

JSON

```json
{
    "code": "string"
}
```

#### Description of request variables

| Variable | Type | Description |
|-|-|-|
| `code` | *string* | Personal code of person |

### Examples of request

```json
{
    "code": "12345678901"
}
```

## Response

status code `204` on succefull operation
