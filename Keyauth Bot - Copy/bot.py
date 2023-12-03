from var import *
import discord
from threading import Lock
from logger import EmbedLogger
from discord import app_commands

guild_id = bot_settings["guild_id"]
lock = Lock()

class MyClient(discord.Client):
    def __init__(self, *, intents: discord.Intents):
        super().__init__(intents=intents)
        self.tree = app_commands.CommandTree(self)

    async def setup_hook(self):
        self.tree.copy_global_to(guild=discord.Object(guild_id))
        await self.tree.sync(guild=discord.Object(guild_id))


intents = discord.Intents.default()
client = MyClient(intents=intents)


async def check_owner(interaction: discord.Interaction) -> bool:
    return str(interaction.user.id) in list(discord_settings["owner_ids"])


@client.tree.command(
    name="key-stock",
    description="How many free keys we have in stock.",
)
async def key_stock(
    interaction: discord.Interaction, 
):
    keys = open("Data/keys.txt").read().splitlines()
    
    if len(keys) <= 0:
        return await interaction.response.send_message(embed=EmbedLogger.error(
            "Oh No! We ran out of free keys!",
            "Sorry, We ran out of free keys. You can always purchase a key if you'd like."
        ).set_footer(text="Boostio"))

    return await interaction.response.send_message(embed=EmbedLogger.info(
        "Grab a key before it runs out!",
        f"We currently have **{len(keys)}** in stock. "
    ).set_footer(text="Boostio"))

@client.tree.command(
    name="gen-key",
    description="Grab a free key!",
)
async def gen_key(
    interaction: discord.Interaction, 
):
    if str(interaction.channel.id) != Config["channel_id"]:
        return await interaction.response.send_message(embed=EmbedLogger.error(
            "Invalid Channel!",
            f'This command is only allowed in <#{Config["channel_id"]}>.'
        ).set_footer(text="Boostio"), ephemeral=True)

    with lock:
        keys = open("Data/keys.txt").read().splitlines()

        if len(keys) <= 0:
            return await interaction.response.send_message(embed=EmbedLogger.error(
                "Oops! We ran out of free keys!",
                "Sorry, We ran out of free keys. You can always purchase a key if you'd like."
            ).set_footer(text="Boostio"))
        
        if str(interaction.user.id) in open("Data/claimed.txt").read().splitlines():
            return await interaction.response.send_message(embed=EmbedLogger.error(
                "Oops! You already claimed a free key!",
                "Sorry, you already **claimed** a free key.\nYou can always purchase another key if you'd like."
            ).set_footer(text="Boostio"))
        
        with open("Data/claimed.txt", "a") as f:
            f.write(str(interaction.user.id) + "\n")

        user = await client.fetch_user(interaction.user.id)

        user_embed = EmbedLogger.info(
            "Enjoy!",
            "Attached below is your free key that you can use."
        )

        user_embed.add_field(name="License", value=keys[0])
        user_embed.set_footer(text="Boostio")

        open("Data/keys.txt", "w").close()

        with open("Data/keys.txt", "w") as f:
            for key in keys[1:]:
                f.write(key "\n")

        await user.send(embed=user_embed)

        return await interaction.response.send_message(embed=EmbedLogger.info(
            "Success! We sent you a dm with your key.",
            "\n**Enjoy your free license!**\n\n*If you have any suggestions on things to add, don't hesitate to tell us.*\n*Support on free licenses will not be provided, you may ask in general chat for help.*"
        ).set_footer(text="Boostio"))


