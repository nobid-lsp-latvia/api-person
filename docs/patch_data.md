# Update Persons data

## Request

```bash
PATCH {host}/1.0/
```

### Authorization

`bearer` token

### Body

JSON

```json
{
    "code": "string",
    "id": "string",
    "givenName": "string",
    "familyName": "string",
    "contacts": [
        {
            "type": "string",
            "value": "string"
        },
        {
            "type": "string",
            "value": "string"
        }
    ]
}
```

**Body SHALL contain at least ONE of `code` or `id` variables.**

#### Description of request variables

| Variable | Type | Description |
|-|-|-|
| `code` | *string* | Personal code of person |
| `id` | *string* | Persons identifier issued on registration |
| `givenName` | *string* | Given name of the person |
| `familyName` | *string* | Family name of the person |
| `contacts` | *array* | Array with contact channels |
| `type` | *string* | type of the channel (`phone` or `email`) |
| `value` | *string* | Value of the channel (`phone number` or `email address`) |

### Examples of request

```json
{
    "code": "12345678901",
    "id": "01JE3M0QX7PXSKS3DT8T3PK678",
    "givenName": "MĀRA",
    "familyName": "PARAUDZIŅA",
    "contacts": [
        {
            "type": "phone",
            "value": "+37123456789"
        },
        {
            "type": "email",
            "value": "example@email.com"
        }
    ]
}
```

## Response

### Body of the response

JSON with actual data in database

```json
{
    "code": "string",
    "id": "string",
    "givenName": "string",
    "familyName": "string",
    "contacts": [
        {
            "type": "string",
            "value": "string"
        },
        {
            "type": "string",
            "value": "string"
        }
    ]
}
```

### Description of response variables

| Variable | Type | Description |
|-|-|-|
| `code` | *string* | Personal code of person |
| `id` | *string* | Persons identifier issued on registration |
| `givenName` | *string* | Given name of the person |
| `familyName` | *string* | Family name of the person |
| `contacts` | *array* | Array with contact channels |
| `type` | *string* | type of the channel (`phone` or `email`) |
| `value` | *string* | Value of the channel (`phone number` or `email address`) |

### Example of response body

```json
{
    "code": "12345678901",
    "id": "01JE3M0QX7PXSKS3DT8T3PK678",
    "givenName": "MĀRA",
    "familyName": "PARAUDZIŅA",
    "contacts": [
        {
            "type": "phone",
            "value": "+37123456789"
        },
        {
            "type": "email",
            "value": "example@email.com"
        }
    ]
}
```
