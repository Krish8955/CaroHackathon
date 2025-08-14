# Carousell Video Commerce App

A full-stack Golang application for a mini-video commerce platform with TikTok-style scrolling UI for buyers and upload interface for sellers.

## 🚀 Quick Start

Just run one command to start the application:

```bash
go run main.go
```

The app will be available at:
- **Buyer Feed**: http://localhost:8080/
- **Seller Upload**: http://localhost:8080/upload

## 🛠️ Tech Stack

- **Backend**: Golang with Gin framework
- **Database**: SQLite with GORM ORM
- **Authentication**: JWT tokens
- **Frontend**: Plain HTML, CSS, Vanilla JavaScript
- **Storage**: Local file storage in `/static/videos/` and `/static/images/`

## 📋 Features

### Buyer Journey
- **TikTok-style Video Feed**: Vertical scrolling video interface
- **Auto-play Videos**: Videos play automatically when in view
- **Interactive Actions**: Like, comment, follow, buy, and share
- **Search Functionality**: Filter videos by keywords
- **Real-time Updates**: Live like counts and comments

### Seller Journey
- **Video Upload**: Upload product videos (max 20MB)
- **Image Upload**: Upload multiple product images (max 5MB each)
- **Listing Creation**: Create detailed product listings
- **Analytics**: View metrics for each listing (views, likes, comments, etc.)

### API Endpoints

#### Authentication
- `POST /auth/signup` - Create user account
- `POST /auth/login` - Login user

#### Buyer Actions
- `GET /feed/recommended` - Get recommended videos
- `POST /carousel/:id/like` - Like/unlike video
- `POST /carousel/:id/comment` - Comment on video
- `POST /carousel/:id/view` - Record video view
- `POST /buy/:id` - Buy product
- `POST /follow/:seller_id` - Follow seller
- `POST /share` - Share video

#### Seller Actions
- `POST /ldp` - Create listing
- `GET /ldp/:id/metrics` - Get listing metrics

#### Upload
- `POST /upload/video` - Upload video file
- `POST /upload/image` - Upload image file

## 🗄️ Database Schema

The application uses SQLite with the following tables:

- **users**: User accounts (buyers and sellers)
- **listings**: Product listings with video URLs
- **likes**: User likes on listings
- **comments**: User comments on listings
- **views**: Video view tracking
- **follows**: User follow relationships
- **orders**: Purchase orders

## 🎯 Demo Data

The application comes pre-seeded with sample data:

### Sample Users
- **John Seller** (john@example.com) - Seller account
- **Jane Seller** (jane@example.com) - Seller account  
- **Bob Buyer** (bob@example.com) - Buyer account
- **Alice Buyer** (alice@example.com) - Buyer account

All users have password: `password`

### Sample Listings
- Amazing Product 1 ($29.99) - Electronics
- Fashion Item 2 ($49.99) - Fashion
- Home Decor 3 ($19.99) - Home & Garden

## 🔧 Development

### Prerequisites
- Go 1.21 or higher
- Git

### Setup
1. Clone the repository
2. Install dependencies: `go mod tidy`
3. Run the application: `go run main.go`

### Project Structure
```
carousell/
├── main.go              # Application entry point
├── go.mod               # Go module file
├── models/              # Database models
│   └── models.go
├── database/            # Database initialization
│   └── database.go
├── auth/                # JWT authentication
│   └── jwt.go
├── middleware/          # HTTP middleware
│   └── auth.go
├── handlers/            # HTTP handlers
│   ├── auth.go
│   ├── listing.go
│   ├── feed.go
│   └── upload.go
├── routes/              # Route definitions
│   └── routes.go
├── templates/           # HTML templates
│   ├── feed.html
│   └── upload.html
├── static/              # Static files (auto-created)
│   ├── videos/
│   └── images/
└── app.db               # SQLite database (auto-created)
```

## 🎨 UI Features

### Buyer Feed (`/`)
- **Dark Theme**: TikTok-style dark interface
- **Full-screen Videos**: Videos fill the entire viewport
- **Smooth Scrolling**: Snap-to-video scrolling behavior
- **Interactive Buttons**: Like, comment, follow, share buttons
- **Search Bar**: Real-time search functionality
- **Product Info**: Price, description, seller info overlay
- **Buy Button**: Direct purchase functionality

### Seller Upload (`/upload`)
- **Modern Design**: Clean, professional interface
- **Drag & Drop**: Upload files by dragging
- **File Validation**: Size and type validation
- **Progress Indicators**: Upload progress bars
- **Preview**: Image and video previews
- **Form Validation**: Required field validation
- **Responsive Design**: Works on mobile and desktop

## 🔒 Security Features

- **JWT Authentication**: Secure token-based auth
- **Password Hashing**: bcrypt password encryption
- **File Validation**: File type and size restrictions
- **CORS Support**: Cross-origin request handling
- **Input Validation**: Request data validation

## 📱 Mobile Support

The application is fully responsive and works on:
- Desktop browsers
- Mobile browsers
- Tablet devices

## 🚀 Deployment

### Local Development
```bash
go run main.go
```

### Production
```bash
go build -o carousell
./carousell
```

### Environment Variables
- `PORT`: Server port (default: 8080)

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

## 📄 License

This project is open source and available under the MIT License.

## 🆘 Support

For issues and questions:
1. Check the console logs for error messages
2. Ensure all dependencies are installed
3. Verify the database file has proper permissions
4. Check that static directories are created

## 🎉 What's Next?

Potential enhancements:
- User profiles and settings
- Advanced search filters
- Payment integration
- Real-time notifications
- Video processing and optimization
- Cloud storage integration
- Admin dashboard
- Analytics and reporting 