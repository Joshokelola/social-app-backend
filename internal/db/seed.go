package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"math/rand"
	"social-app-backend/internal/store"
	"time"
)

var firstNames = []string{
	"James", "Emma", "Liam", "Olivia", "Noah", "Ava", "William", "Sophia",
	"Lucas", "Isabella", "Mason", "Mia", "Ethan", "Charlotte", "Oliver",
	"Amelia", "Jacob", "Harper", "Daniel", "Evelyn", "Henry", "Abigail",
	"Sebastian", "Emily", "Alexander", "Elizabeth", "David", "Sofia",
	"Joseph", "Avery", "Carter", "Ella", "Owen", "Scarlett", "Wyatt",
}

var lastNames = []string{
	"Smith", "Johnson", "Williams", "Brown", "Jones", "Garcia", "Miller",
	"Davis", "Rodriguez", "Martinez", "Hernandez", "Lopez", "Gonzalez",
	"Wilson", "Anderson", "Thomas", "Taylor", "Moore", "Jackson", "Martin",
	"Lee", "Thompson", "White", "Harris", "Clark", "Lewis", "Robinson",
	"Walker", "Hall", "Young", "Allen", "King", "Wright", "Scott", "Green",
}

var usernames = []string{
	"shadowcoder92", "pixelwanderer", "cyberninja77", "moonlight_dev",
	"quantumleap23", "stormbreaker88", "neonglitch", "codewizard101",
	"stardusthacker", "phoenixrise34", "digitalwolf", "thunderbolt99",
	"mysticbyte", "ironforge55", "blazerunner", "voidwalker22",
	"crystalmage", "shadowhunter86", "cyberstorm", "nightcrawler12",
	"techsavvy91", "ghostrider77", "quantumdrift", "stormchaser45",
	"nebulastrike", "codeknight88", "pixelmaster", "darkphoenix33",
	"cybervoid", "thunderstrike", "moonwalker99", "shadowblade22",
	"starforge", "nightshade77", "quantumecho", "stormwarden",
	"cyberphoenix44", "voidhunter", "techwarrior55", "ghostbyte",
	"blazewalker88", "shadowstorm", "moonforge33", "cyberdrift",
	"starrunner22", "nightblade99", "quantumstorm", "phoenixbyte77",
	"voidstrike", "techshadow44",
}

// Structured content with related titles, content, tags, and comments
type PostTemplate struct {
	Title    string
	Content  string
	Tags     []string
	Comments []string
}

var postTemplates = []PostTemplate{
	{
		Title:   "Why Dark Souls is Actually the Perfect Meditation Game",
		Content: "Honestly, I never thought I'd be the type to rage quit, but here we are. Three hours into this boss fight and I'm questioning my life choices. Maybe it's time to switch to Animal Crossing.",
		Tags:    []string{"gaming", "eldenring", "mentalhealth"},
		Comments: []string{
			"This is exactly what I needed to hear today, thank you!",
			"Hard disagree on this one, but I respect your opinion.",
			"I tried this once and nearly burned down my kitchen.",
			"My therapist is gonna love hearing about this next week.",
		},
	},
	{
		Title:   "I Tried Meal Prepping for 30 Days and Here's What Happened",
		Content: "My grocery bill has doubled in the past year but my paycheck definitely hasn't. Either I'm buying gold-plated bananas or the economy is just wild right now. Probably both.",
		Tags:    []string{"mealprep", "lifestyle", "budgeting"},
		Comments: []string{
			"Been doing this for years and can confirm it works!",
			"My bank account felt this comment personally.",
			"Instructions unclear, accidentally joined a cult.",
			"Bookmark saved, will definitely forget about this later.",
		},
	},
	{
		Title:   "The Unwritten Rules Every Basketball Pickup Game Player Should Know",
		Content: "Local gym is playing the same playlist they've had for three years. I know every word to songs I don't even like. Someone please update the music before I lose my mind.",
		Tags:    []string{"basketball", "sports", "lifestyle"},
		Comments: []string{
			"This post hit different at 3am not gonna lie",
			"Been doing this for years and can confirm it works!",
			"Why is this so relatable it hurts 😭",
			"Sir, this is a Wendy's... but also you're not wrong.",
		},
	},
	{
		Title:   "Building My First Gaming PC: A $800 Budget Build That Actually Works",
		Content: "Built some furniture today without looking at instructions first. Three hours later I had abstract art and a pile of regret. IKEA manuals exist for a reason.",
		Tags:    []string{"pcbuild", "gaming", "budgeting"},
		Comments: []string{
			"Instructions unclear, accidentally joined a cult.",
			"Your content always makes my day better, keep it up!",
			"Wait, is this actually legal? Asking for a friend...",
			"Updated my resume with 'professional procrastinator' after reading this.",
		},
	},
	{
		Title:   "How I Finally Learned to Wake Up at 5 AM (Without Hating Life)",
		Content: "Tried the whole 'wake up early and be productive' thing. Day 1: felt amazing. Day 3: questioning reality. Day 7: back to my normal chaotic sleep schedule. Some of us are just night owls.",
		Tags:    []string{"morningroutine", "productivity", "lifestyle"},
		Comments: []string{
			"This is exactly what I needed to hear today, thank you!",
			"Why is this so relatable it hurts 😭",
			"My therapist is gonna love hearing about this next week.",
			"Currently doing this while reading your post, meta much?",
		},
	},
	{
		Title:   "Valorant's New Agent is Either Broken or I'm Just Bad",
		Content: "Anyone else think the new update completely broke the game balance? My main character feels like they're fighting with pool noodles now. Developers really need to test these patches better.",
		Tags:    []string{"valorant", "gaming", "esports"},
		Comments: []string{
			"Hard disagree on this one, but I respect your opinion.",
			"Anyone else here from TikTok? No? Just me? Cool.",
			"This aged like milk but in the best way possible.",
			"Delete this before my boss sees it and gets ideas.",
		},
	},
	{
		Title:   "Why Your Morning Coffee Routine is Ruining Your Day",
		Content: "Local coffee shop changed their WiFi password and didn't tell anyone. Watched five people have mini breakdowns trying to work. Modern problems require modern solutions, I guess.",
		Tags:    []string{"coffee", "productivity", "lifestyle"},
		Comments: []string{
			"This is exactly what I needed to hear today, thank you!",
			"My mom literally just said the same thing yesterday lol",
			"Sir, this is a Wendy's... but also you're not wrong.",
			"Been doing this for years and can confirm it works!",
		},
	},
	{
		Title:   "I Lived Without Social Media for 6 Months - Here's What Changed",
		Content: "Started tracking my screen time and wow, 8 hours a day on my phone? That's literally a full-time job of scrolling. Time to make some changes before I forget what sunlight feels like.",
		Tags:    []string{"socialmedia", "mentalhealth", "productivity"},
		Comments: []string{
			"This is exactly what I needed to hear today, thank you!",
			"Why is this so relatable it hurts 😭",
			"My therapist is gonna love hearing about this next week.",
			"Bookmark saved, will definitely forget about this later.",
		},
	},
	{
		Title:   "The Hidden Cost of Fast Fashion Nobody Talks About",
		Content: "My grocery bill has doubled in the past year but my paycheck definitely hasn't. Either I'm buying gold-plated bananas or the economy is just wild right now. Probably both.",
		Tags:    []string{"fashion", "budgeting", "lifestyle"},
		Comments: []string{
			"My bank account felt this comment personally.",
			"This is exactly what I needed to hear today, thank you!",
			"Hard disagree on this one, but I respect your opinion.",
			"Delete this before my boss sees it and gets ideas.",
		},
	},
	{
		Title:   "Why Chess is Making a Comeback Among Gen Z",
		Content: "Found my old gaming console in the closet and spent six hours playing childhood favorites. Graphics were terrible but somehow more fun than anything recent. Nostalgia is powerful.",
		Tags:    []string{"chess", "gaming", "lifestyle"},
		Comments: []string{
			"This aged like milk but in the best way possible.",
			"Been doing this for years and can confirm it works!",
			"Anyone else here from TikTok? No? Just me? Cool.",
			"Why is this so relatable it hurts 😭",
		},
	},
	{
		Title:   "My Minimalist Apartment Tour: Living Large in 400 Square Feet",
		Content: "Attempted to organize my entire digital life today. Started with photos, ended up crying over memories from 2019. Digital decluttering is emotional work nobody warned me about.",
		Tags:    []string{"minimalism", "lifestyle", "mentalhealth"},
		Comments: []string{
			"This is exactly what I needed to hear today, thank you!",
			"Why is this so relatable it hurts 😭",
			"Your content always makes my day better, keep it up!",
			"Bookmark saved, will definitely forget about this later.",
		},
	},
	{
		Title:   "The Science of Why We Choke Under Pressure in Esports",
		Content: "Finally beat that level everyone said was impossible. Took me 47 attempts and I may have thrown my controller twice, but victory tastes so sweet. Time to humble-brag on social media.",
		Tags:    []string{"esports", "gaming", "mentalhealth"},
		Comments: []string{
			"Been doing this for years and can confirm it works!",
			"My therapist is gonna love hearing about this next week.",
			"This post hit different at 3am not gonna lie",
			"Currently doing this while reading your post, meta much?",
		},
	},
	{
		Title:   "How Indoor Plants Saved My Mental Health During Remote Work",
		Content: "Tried meditation for stress relief. Spent the entire session thinking about my to-do list and planning dinner. Pretty sure I'm doing this wrong but at least I sat still.",
		Tags:    []string{"mentalhealth", "lifestyle", "productivity"},
		Comments: []string{
			"This is exactly what I needed to hear today, thank you!",
			"My therapist is gonna love hearing about this next week.",
			"Your content always makes my day better, keep it up!",
			"Why is this so relatable it hurts 😭",
		},
	},
	{
		Title:   "Why I Ditched Spotify for Vinyl Records (And You Should Too)",
		Content: "New season just dropped and I already know I'm about to disappear from society for the next week. Sorry friends, fictional characters need me more right now. You understand.",
		Tags:    []string{"vinyl", "lifestyle", "budgeting"},
		Comments: []string{
			"Hard disagree on this one, but I respect your opinion.",
			"My bank account felt this comment personally.",
			"This aged like milk but in the best way possible.",
			"Been doing this for years and can confirm it works!",
		},
	},
	{
		Title:   "Marathon Training: Week 8 Reality Check",
		Content: "Marathon training is going great if by great you mean I can barely walk up stairs without wheezing. But hey, progress is progress, right? Right? Please tell me it gets easier.",
		Tags:    []string{"sports", "lifestyle", "mentalhealth"},
		Comments: []string{
			"Been doing this for years and can confirm it works!",
			"Why is this so relatable it hurts 😭",
			"This is exactly what I needed to hear today, thank you!",
			"Your content always makes my day better, keep it up!",
		},
	},
}

func Seed(store store.Storage, db *sql.DB) error {
	// Initialize random seed
	rand.Seed(time.Now().UnixNano())

	ctx := context.Background()

	users := generateUsers(100)
	tx, _ := db.BeginTx(ctx, nil)

	for _, user := range users {
		log.Printf("Creating user: FirstName='%s', LastName='%s', Username='%s'",
			user.FirstName, user.LastName, user.Username)
		if err := store.Users.Create(ctx, tx, user); err != nil {
			_ = tx.Rollback()
			log.Printf("Error creating user %+v: %v", user, err)
			return err
		}
	}
	err := tx.Commit()
	if err != nil {
		return err
	}
	posts := generatePosts(200, users)
	for _, post := range posts {
		if err := store.Posts.Create(ctx, post); err != nil {
			log.Printf("Error creating post: %v, err: %v", post, err)
			return err
		}
	}

	comments := generateComments(500, users, posts)
	for _, comment := range comments {
		if err := store.Comments.Create(ctx, comment); err != nil {
			log.Printf("Error creating comment: %v, err: %v", comment, err)
			return err
		}
	}

	log.Println("Seeding complete")
	return nil
}

func generateUsers(num int) []*store.User {
	users := make([]*store.User, num)
	for i := 0; i < num; i++ {
		users[i] = &store.User{
			FirstName: firstNames[rand.Intn(len(firstNames))],
			LastName:  lastNames[rand.Intn(len(lastNames))],
			Username:  usernames[i%len(usernames)] + fmt.Sprintf("%d", i),
			Email:     usernames[i%len(usernames)] + fmt.Sprintf("%d", i) + "@example.com",
			//	RoleId:    1,
			Role: store.Role{
				Name: "user",
			},
			// Password:  "12345678",
		}
	}
	return users
}

func generatePosts(num int, users []*store.User) []*store.Post {
	posts := make([]*store.Post, num)
	for i := 0; i < num; i++ {
		user := users[rand.Intn(len(users))]
		template := postTemplates[rand.Intn(len(postTemplates))]

		posts[i] = &store.Post{
			UserID:  user.Id,
			Title:   template.Title,
			Content: template.Content,
			Tags:    template.Tags,
		}
	}
	return posts
}

func generateComments(num int, users []*store.User, posts []*store.Post) []*store.Comment {
	cms := make([]*store.Comment, num)
	for i := 0; i < num; i++ {
		post := posts[rand.Intn(len(posts))]
		user := users[rand.Intn(len(users))]

		// Find the template for this post to get relevant comments
		var relevantComments []string
		for _, template := range postTemplates {
			if template.Title == post.Title {
				relevantComments = template.Comments
				break
			}
		}

		// If no specific comments found, use a generic one
		if len(relevantComments) == 0 {
			relevantComments = []string{"This is interesting!", "Thanks for sharing!"}
		}

		cms[i] = &store.Comment{
			PostId:  post.ID,
			UserId:  user.Id,
			Content: relevantComments[rand.Intn(len(relevantComments))],
		}
	}
	return cms
}
