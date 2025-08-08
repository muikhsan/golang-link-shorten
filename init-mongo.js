// MongoDB initialization script
db = db.getSiblingDB('url_shortener');

// Create a user for the application
db.createUser({
  user: 'app_user',
  pwd: 'app_password',
  roles: [
    {
      role: 'readWrite',
      db: 'url_shortener'
    }
  ]
});

// Create the urls collection
db.createCollection('urls');

// Create index on short_code for uniqueness and performance
db.urls.createIndex({ "short_code": 1 }, { unique: true });

// Create index on created_at for sorting
db.urls.createIndex({ "created_at": 1 });

print('Database initialization completed successfully!');
