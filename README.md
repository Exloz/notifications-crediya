# Loan Application Notifications Lambda

Esta función Lambda en Go procesa mensajes de SQS para enviar notificaciones por email cuando se actualiza el estado de una solicitud de préstamo.

## Arquitectura

```
SQS Queue → Lambda Function → SNS Topic → Email Service
```

## Estructura del Proyecto

```
notifications-lambda/
├── main.go                    # Punto de entrada de la Lambda
├── handlers/
│   └── notification_handler.go # Procesamiento de mensajes SQS
├── services/
│   └── sns_service.go         # Cliente SNS para envío de emails
├── models/
│   └── notification.go        # Estructuras de datos
├── go.mod                     # Dependencias de Go
└── README.md                  # Este archivo
```

## Variables de Entorno Requeridas

```bash
# AWS Configuration
AWS_REGION=us-east-1

# SNS Configuration
SNS_TOPIC_ARN=arn:aws:sns:us-east-1:123456789012:loan-notifications
```

## Formato del Mensaje SQS

```json
{
  "applicationId": "uuid-string",
  "clientId": "client-123",
  "clientEmail": "client@example.com",
  "newStatus": 3,
  "decisionTimestamp": "2024-01-15T10:30:00Z",
  "amount": 50000.00,
  "term": 12,
  "loanTypeId": 1
}
```

## Despliegue en AWS

### Paso 1: Crear el paquete de despliegue

```bash
# Compilar la función (IMPORTANTE: usar 'bootstrap' como nombre del binario)
cd notifications-lambda
GOOS=linux GOARCH=amd64 go build -o bootstrap main.go

# Crear archivo zip
zip deployment.zip bootstrap
```

### Paso 2: Crear la función Lambda en AWS Console

1. Ve a AWS Lambda Console
2. Click "Create function"
3. Selecciona "Author from scratch"
 4. Configura:
   - **Function name**: `loan-application-notifications`
   - **Runtime**: `Go 1.x`
   - **Architecture**: `x86_64`
   - **Execution role**: Crea un nuevo rol con permisos para SQS y SNS

### Paso 2.5: ⚠️ IMPORTANTE - Configurar Handler

**ANTES de subir el código**, en la sección "Runtime settings":
- **Handler**: `bootstrap` (NO usar `main`)

### Paso 3: Subir el código

1. En la sección "Code" de la Lambda
2. Selecciona "Upload from" → ".zip file"
3. Sube el archivo `deployment.zip`

### Paso 4: Configurar variables de entorno

En la sección "Configuration" → "Environment variables":
- `AWS_REGION`: `us-east-1`
- `SNS_TOPIC_ARN`: `arn:aws:sns:us-east-1:YOUR_ACCOUNT:loan-notifications`

### Paso 5: Configurar el trigger SQS

1. En "Configuration" → "Triggers"
2. Click "Add trigger"
3. Selecciona "SQS"
4. Configura:
   - **SQS queue**: Selecciona tu cola `loan-application-notifications`
   - **Batch size**: `1` (procesar un mensaje a la vez)

### Paso 6: Configurar permisos IAM

El rol de ejecución debe tener estos permisos:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "sqs:ReceiveMessage",
        "sqs:DeleteMessage",
        "sqs:GetQueueAttributes"
      ],
      "Resource": "arn:aws:sqs:us-east-1:YOUR_ACCOUNT:loan-application-notifications"
    },
    {
      "Effect": "Allow",
      "Action": [
        "sns:Publish"
      ],
      "Resource": "arn:aws:sns:us-east-1:YOUR_ACCOUNT:loan-notifications"
    },
    {
      "Effect": "Allow",
      "Action": [
        "logs:CreateLogGroup",
        "logs:CreateLogStream",
        "logs:PutLogEvents"
      ],
      "Resource": "arn:aws:logs:*:*:*"
    }
  ]
}
```

## Testing

### Test local (opcional)

```bash
# Instalar AWS SAM CLI
pip install aws-sam-cli

# Crear template SAM
# sam local invoke -e event.json
```

### Test con mensaje de ejemplo

```json
{
  "Records": [
    {
      "messageId": "test-message-id",
      "body": "{\"applicationId\":\"550e8400-e29b-41d4-a716-446655440000\",\"clientId\":\"client-123\",\"clientEmail\":\"test@example.com\",\"newStatus\":3,\"decisionTimestamp\":\"2024-01-15T10:30:00Z\",\"amount\":50000.00,\"term\":12,\"loanTypeId\":1}"
    }
  ]
}
```

## Monitoreo

- **CloudWatch Logs**: Revisa los logs de la función Lambda
- **CloudWatch Metrics**: Monitorea métricas de rendimiento
- **X-Ray**: Para tracing distribuido (opcional)

## Troubleshooting

### Errores comunes:

1. **"SNS_TOPIC_ARN environment variable is required"**
   - Verifica que la variable de entorno esté configurada correctamente

2. **"client email is required but not provided"**
   - El mensaje SQS debe incluir el campo `clientEmail`

3. **Permisos IAM insuficientes**
   - Verifica que el rol tenga permisos para SQS y SNS

## Desarrollo Local

```bash
# Instalar dependencias
go mod tidy

# Ejecutar tests (si los agregas)
go test ./...

# Compilar
go build -o bootstrap main.go
```

## Troubleshooting

### Errores Comunes

#### ❌ `Runtime.InvalidEntrypoint` / `Couldn't find valid bootstrap`

**Síntomas:**
```
Error: Couldn't find valid bootstrap(s): [/var/task/bootstrap /opt/bootstrap]
Runtime.InvalidEntrypoint
```

**Causas y Soluciones:**

1. **Handler incorrecto:**
   - ❌ Handler: `main`
   - ✅ Handler: `bootstrap`

2. **Nombre del binario incorrecto:**
   ```bash
   # ❌ Incorrecto
   go build -o main main.go

   # ✅ Correcto
   go build -o bootstrap main.go
   ```

3. **Archivo ZIP mal estructurado:**
   ```bash
   # ✅ Correcto: bootstrap en la raíz del ZIP
   zip deployment.zip bootstrap

   # ❌ Incorrecto: subdirectorio
   zip -r deployment.zip .
   ```

#### ❌ Función no procesa mensajes SQS

**Verificar:**
1. Trigger SQS configurado correctamente
2. Permisos IAM incluyen `sqs:ReceiveMessage`
3. Variable `SNS_TOPIC_ARN` configurada
4. Logs en CloudWatch para debugging

#### ❌ Emails no se envían

**Verificar:**
1. SNS Topic existe y tiene suscripciones activas
2. Permisos IAM incluyen `sns:Publish`
3. Email confirmado en SNS (revisar inbox de spam)
4. Logs muestran envío exitoso

### Logs de Debugging

```bash
# Ver logs de la función
aws logs tail /aws/lambda/loan-application-notifications --follow

# Ver logs específicos de una ejecución
aws logs get-log-events \
  --log-group-name /aws/lambda/loan-application-notifications \
  --log-stream-name $(aws logs describe-log-streams \
    --log-group-name /aws/lambda/loan-application-notifications \
    --order-by LastEventTime \
    --descending \
    --max-items 1 \
    --query 'logStreams[0].logStreamName' \
    --output text)
```