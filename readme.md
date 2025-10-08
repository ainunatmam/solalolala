# Solalolala

A modern web application built with Go Fiber that leverages artificial intelligence to evaluate CVs against job descriptions using OpenAI and Qdrant vector database for semantic search and matching.

## 📋 Features

- **CV Upload & Processing**: Upload CV files and process them using AI
- **Job Description Management**: Upload and process job descriptions
- **Rubric Management**: Define and manage evaluation rubrics
- **AI-Powered Evaluation**: Use OpenAI to evaluate CVs against job requirements
- **Vector Search**: Utilize Qdrant for efficient semantic search and similarity matching
- **Asynchronous Processing**: Background job processing using Asynq
- **RESTful API**: Clean API endpoints for all operations
- **File Storage**: Organized file storage for CVs, job descriptions, and rubrics

## 🚀 Tech Stack

- **Framework**: [Go Fiber](https://gofiber.io/) - Fast HTTP web framework
- **AI Integration**: [OpenAI API](https://openai.com/) - For text processing and evaluation
- **Vector Database**: [Qdrant](https://qdrant.tech/) - For semantic search and similarity matching
- **Background Jobs**: [Asynq](https://github.com/hibiken/asynq) - Distributed task queue
- **Validation**: [Go Playground Validator](https://github.com/go-playground/validator) - Struct validation
- **Environment**: [GoDotEnv](https://github.com/joho/godotenv) - Environment variable management

## 📁 Project Structure

```
solalolala/
├── bootstrap/           # Application initialization
├── entity/             # Data structures and models
├── handlers/           # HTTP request handlers
├── libraries/          # External service integrations
├── presentation/       # Request/Response models
├── routes/            # API route definitions
├── services/          # Business logic layer
├── uploads/           # File storage directories
├── utilities/         # Helper functions
└── vendor/           # Go modules (dependencies)
```

## 🔧 Installation

### Prerequisites

- Go 1.24.0 or higher
- Redis (for Asynq background jobs)
- OpenAI API Key
- Qdrant instance (cloud or self-hosted)

### Environment Setup

1. Clone the repository:

```bash
git clone <repository-url>
cd solaloalala
```

2. Create a `.env` file in the root directory:

```env
OPENAI_API_KEY=your_openai_api_key_here
QDRANT_HOST=your_qdrant_host
QDRANT_API_KEY=your_qdrant_api_key
```

3. Install dependencies:

```bash
go mod download
```

4. Run the application:

```bash
go run main.go
```

The server will start on `http://localhost:3000`

## 📚 API Endpoints

### Main Evaluation Endpoints

- `POST /api/upload` - Upload CV files for evaluation
- `POST /api/evaluate` - Trigger CV evaluation process
- `GET /api/result/:id` - Get evaluation results

### Console Management Endpoints

#### Job Description Management

- `POST /api/console/job-description/upload` - Upload job description
- `POST /api/console/job-description/process` - Process job description
- `GET /api/console/job-description/init-collection` - Initialize job description collection

#### Rubric Management

- `POST /api/console/rubric/upload` - Upload rubric
- `POST /api/console/rubric/process` - Process rubric
- `GET /api/console/rubric/init-collection` - Initialize rubric collection

## 🏗️ Architecture

### Core Components

1. **Bootstrap Layer**: Application initialization and configuration
2. **Handlers**: HTTP request processing and validation
3. **Services**: Business logic and orchestration
4. **Libraries**: External service integrations (OpenAI, Qdrant)
5. **Entities**: Data models and structures

### Data Flow

1. **Upload**: Files are uploaded through API endpoints
2. **Processing**: Files are processed and converted to embeddings
3. **Storage**: Embeddings are stored in Qdrant vector database
4. **Evaluation**: AI evaluates CVs against job descriptions using semantic similarity
5. **Results**: Evaluation results are returned through API

## 🔄 Background Processing

The application uses Asynq for handling background tasks such as:

- File processing
- Embedding generation
- AI evaluation jobs

## 🛠️ Development

### Running in Development Mode

```bash
go run main.go
```

## 📝 Usage Example

### 1. Initialize Collections

Before using the system, initialize the required collections:

```bash
# Initialize job description collection
GET http://localhost:3000/api/console/job-description/init-collection

# Initialize rubric collection
GET http://localhost:3000/api/console/rubric/init-collection
```

### 2. Upload and Process Job Description

```bash
# Upload job description
POST http://localhost:3000/api/console/job-description/upload
Content-Type: multipart/form-data
File: job_description.pdf

# Process job description
POST http://localhost:3000/api/console/job-description/process
```

### 3. Upload and Process Rubric

```bash
# Upload rubric
POST http://localhost:3000/api/console/rubric/upload
Content-Type: multipart/form-data
File: rubric.pdf

# Process rubric
POST http://localhost:3000/api/console/rubric/process
```

### 4. Evaluate CV

```bash
# Upload CV
POST http://localhost:3000/api/upload
Content-Type: multipart/form-data
File: cv.pdf

# Trigger evaluation
POST http://localhost:3000/api/evaluate
Content-Type: application/json
{
  "cv_id": "uploaded_cv_id"
}

# Get results
GET http://localhost:3000/api/result/{evaluation_id}
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🆘 Support

If you have any questions or issues, please open an issue on the repository or contact the development team.

---

**Built with ❤️ using Go Fiber**
