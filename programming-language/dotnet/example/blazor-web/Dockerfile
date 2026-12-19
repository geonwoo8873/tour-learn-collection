FROM mcr.microsoft.com/dotnet/sdk:11.0-alpine3.25 AS build

WORKDIR /app

COPY . .

RUN dotnet restore
RUN dotnet build --no-restore -c Release
RUN dotnet publish --no-restore -c Release -o /app/publish

#-------------------------------[Multi-stage Build]-----------------------------------------
FROM mcr.microsoft.com/dotnet/aspnet:11.0-alpine3.25 AS runtime

WORKDIR /app

USER 65532:65532

COPY --chown=65532:65532 --from=build /app/publish .

ENV ASPNETCORE_HTTP_PORTS=5059
EXPOSE 5059

CMD ["dotnet", "blazor-web.dll"]
#-------------------------------[End of Multi-stage Build]----------------------------------

# Terminal Dockerfile Build Target Command : docker build -t web:v1.0.0 . --target runtime