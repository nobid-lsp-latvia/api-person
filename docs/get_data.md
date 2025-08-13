# Get Persons data

## Request

```bash
POST {host}/1.0/
```

### Authorization

`bearer` token

### Body

JSON

```json
{
  "code": "string",
  "id": "string"
}
```

**Body SHALL contain at least ONE of those variables.**

#### Description of request variables

| Variable | Type | Description |
|-|-|-|
| `code` | *string* | Personal code of person |
| `id` | *string* | Persons identifier issued on registration |

### Examples

#### Bouth

```json
{
  "code": "12345678901",
  "id": "01JE3M0QX7PXSKS3DT8T3PK678"
}
```

#### just `code`

```json
{
  "code": "12345678901"
}
```

#### just `id`

```json
{
  "id": "01JE3M0QX7PXSKS3DT8T3PK678"
}
```

## Response

### `404` status code

when you receive 404 status code, it means, that person with provided person code is not registrated (onboarded)

### Response with registrated data

#### Body of the response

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

#### Description of response variables

| Variable | Type | Description |
|-|-|-|
| `code` | *string* | Personal code of person |
| `id` | *string* | Persons identifier issued on registration |
| `givenName` | *string* | Given name of the person |
| `familyName` | *string* | Family name of the person |
| `contacts` | *array* | Array with contact channels |
| `type` | *string* | type of the channel (`phone` or `email`) |
| `value` | *string* | Value of the channel (`phone number` or `email address`) |

#### Example of response body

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
