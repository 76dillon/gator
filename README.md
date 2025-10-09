# gator


#Get into postgres gator database
psql postgres

\c gator

#Up/down migrations
goose postgres "postgres://mattdillon:@localhost:5432/gator" up/down