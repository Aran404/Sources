import sys
import aiohttp
from var import *
import discord
from typing import Union
from datetime import datetime
from colorama import init, Fore

init()


class EmbedLogger:
    @staticmethod
    def error(title: str, content: str) -> type[discord.Embed]:
        return discord.Embed(
            color=discord.Color.red(),
            title=title + " " + discord_settings["logger"]["emojis"]["error"] or "❌",
            description=content,
            timestamp=datetime.now(),
        )

    @staticmethod
    def success(title: str, content: str) -> type[discord.Embed]:
        return discord.Embed(
            color=discord.Color.green(),
            title=title + " " + discord_settings["logger"]["emojis"]["success"] or "✅",
            description=content,
            timestamp=datetime.now(),
        )

    @staticmethod
    def unauth() -> type[discord.Embed]:
        return discord.Embed(
            color=discord.Color.red(),
            title="Access Denied "
            + discord_settings["logger"]["emojis"]["unauthorized"]
            or "❌",
            description=f"You do not have permissions to access this command. Please contact the respective owner if you believe this is a mistake.",
            timestamp=datetime.now(),
        )

    @staticmethod
    def info(title: str, content: str) -> type[discord.Embed]:
        colour = (
            int(str(discord_settings["logger"]["embed_color"]).replace("#", "0x"), 0)
            if discord_settings["logger"]["embed_color"] != ""
            else discord.Color.blurple()
        )

        return discord.Embed(
            color=colour,
            title=title + " " + discord_settings["logger"]["emojis"]["info"] or "✅",
            description=content,
            timestamp=datetime.now(),
        )

    @staticmethod
    async def webhook_send(
        embed: discord.Embed,
    ) -> None:
        async with aiohttp.ClientSession() as session:
            client = discord.Webhook.from_url(
                discord_settings["webhook"], session=session
            )

            await client.send(embed=embed)


class Logger:
    @staticmethod
    def log(
        *content: Union[tuple[str], tuple[int]], type: Union[bool, None] = True
    ) -> None:
        match (type):
            case True:
                sys.stdout.write(
                    f"{Fore.RESET}[{Fore.MAGENTA}{Utils.get_time()}{Fore.RESET}] ({Fore.LIGHTBLUE_EX}^{Fore.RESET}) "
                    + Fore.GREEN
                    + " | ".join(map(str, content))
                    + "\n"
                )
            case False:
                sys.stdout.write(
                    f"{Fore.RESET}[{Fore.MAGENTA}{Utils.get_time()}{Fore.RESET}] ({Fore.LIGHTBLUE_EX}>{Fore.RESET}) "
                    + Fore.RED
                    + " | ".join(map(str, content))
                    + "\n"
                )
            case None:
                sys.stdout.write(
                    f"{Fore.RESET}[{Fore.MAGENTA}{Utils.get_time()}{Fore.RESET}] ({Fore.LIGHTBLUE_EX}<{Fore.RESET}) "
                    + Fore.YELLOW
                    + " | ".join(map(str, content))
                    + "\n"
                )
            case _:
                sys.stdout.write(
                    f"{Fore.RESET}[{Fore.MAGENTA}{Utils.get_time()}{Fore.RESET}] ({Fore.LIGHTBLUE_EX}^{Fore.RESET}) "
                    + Fore.CYAN
                    + " | ".join(map(str, content))
                    + "\n"
                )
